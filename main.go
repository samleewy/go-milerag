package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path"

	"google.golang.org/protobuf/types/known/structpb"
	"samleewy.com/milerag/internal/conversionutils"
	"samleewy.com/milerag/internal/fileutils"

	"github.com/joho/godotenv"
	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/responses"
	"github.com/pinecone-io/go-pinecone/v5/pinecone"
)

type ChunkResult struct {
	ID   string `json:"id"`
	Text string `json:"chunk_text"`
}

func main() {
	const skipLLM = true

	godotenv.Load()

	openaiClient := openai.NewClient()
	pc, err := pinecone.NewClient(pinecone.NewClientParams{
		ApiKey: os.Getenv("PINECONE_API_KEY"),
	})
	if err != nil {
		log.Fatalf("unable to initialize pinecone client: %v", err)
	}

	dirNames, err := fileutils.ListFolderNameInDir("./output")
	if err != nil {
		log.Fatalf("unable to get list folder name (scraped article folder) from output: %v", err)
	}
	for _, dirName := range dirNames {
		log.Printf("[processing] %s", dirName)
		dirPath := path.Join("./output", dirName)
		htmlPath := path.Join(dirPath, "clean.html")

		htmlInBytes, err := os.ReadFile(htmlPath)
		if err != nil {
			log.Fatalf("unable to read file %s: %v", htmlPath, err)
		}
		html := string(htmlInBytes)

		// to markdown
		markdown, err := convertHtmlToMarkdown(html)
		if err != nil {
			log.Fatalf("unable to convert to markdown: %v", err)
		}
		err = fileutils.WriteFileAndCreateDir(fmt.Sprintf("%s/result.md", dirPath), []byte(markdown))
		if err != nil {
			log.Fatalf("unable to save file result.md: %v", err)
		}

		// call openai
		var chunkResultList []ChunkResult
		llmOutputPath := fmt.Sprintf("%s/llm_output.json", dirPath)
		if skipLLM {
			log.Printf("Skipping LLM call, getting results from %s", llmOutputPath)
			llmOutputText, err := os.ReadFile(llmOutputPath)
			if err != nil {
				log.Printf("unable to read file %s: %v", llmOutputPath, err)
			}
			err = json.Unmarshal([]byte(llmOutputText), &chunkResultList)
			if err != nil {
				log.Printf("error deserialising JSON: %v", err)
			}
		} else {
			log.Println("calling LLM")
			llmResponseStr, err := sendMarkdownToLlm(&openaiClient, markdown)
			if err != nil {
				log.Printf("unable to get response from LLM: %v", err)
			}
			err = fileutils.WriteFileAndCreateDir(llmOutputPath, []byte(llmResponseStr))
			log.Println("done with LLM")

			err = json.Unmarshal([]byte(llmResponseStr), &chunkResultList)
			if err != nil {
				log.Printf("error deserialising JSON: %v", err)
			}
		}

		var vectorsToPushPinecone []*pinecone.Vector
		for _, chunkResult := range chunkResultList {
			chunkOutputPath := path.Join(dirPath, "chunks", fmt.Sprintf("%s.md", chunkResult.ID))
			log.Printf("[chunk] writing to: %s", chunkOutputPath)
			err = fileutils.WriteFileAndCreateDir(chunkOutputPath, []byte(chunkResult.Text))
			if err != nil {
				log.Printf("failed to write into %s: %v", chunkOutputPath, err)
			}

			// send to openai for embedding
			log.Printf("[LLM embedding] getting embeddings")
			embeddingsResp, err := getEmbeddingsFromLlm(&openaiClient, chunkResult.Text)
			if err != nil {
				log.Printf("failed to get embeddings from openai for %s: %v", chunkOutputPath, err)
			}
			embeddingsJson, err := json.Marshal(embeddingsResp[0].Embedding)
			if err != nil {
				log.Printf("unable to stringify embeddings to JSON: %v", err)
			}

			// save into output/chunks/embeddings for cache
			chunkEmbeddingOutputPath := path.Join(dirPath, "chunks", "embeddings", fmt.Sprintf("%s.json", chunkResult.ID))
			err = fileutils.WriteFileAndCreateDir(chunkEmbeddingOutputPath, embeddingsJson)
			if err != nil {
				log.Printf("failed to write into %s: %v", chunkEmbeddingOutputPath, err)
			}
			embeddingsInFloat32 := conversionutils.Float64ToFloat32(embeddingsResp[0].Embedding)
			metadataMap := map[string]any{
				"chunk_text": chunkResult.Text,
			}
			metadata, err := structpb.NewStruct(metadataMap)

			// upsert into pinecone
			vector := pinecone.Vector{
				Id:       fmt.Sprintf("%s-%s", dirName, chunkResult.ID),
				Values:   &embeddingsInFloat32,
				Metadata: metadata,
			}
			vectorsToPushPinecone = append(vectorsToPushPinecone, &vector)
		}

		count, err := upsertEmbeddings(pc, vectorsToPushPinecone)
		if err != nil {
			log.Fatalf("unable to upsert embeddings to pinecone: %v", err)
		}
		log.Printf("[pinecone] upserted %v vector", count)
	}
}

func sendMarkdownToLlm(client *openai.Client, markdown string) (string, error) {
	prompt := `
	You are an assistant in the indexing pipeline for a Retrieval-augmented generation (RAG) application.
    The application is a chat bot that assists users with questions relating to mlies hacking, the process of getting miles from credit card spendings,
    allowing them to exchange "miles" for flight tickets and other reward partners. The goal is to maximise the number of miles obtained from spendings.

    Your job is: given an article from A mile hacking expert guru, chunk it into different sections (markdown format) so that it's easily searchable by RAG later on. IMPORTANT, DO NOT alter the context of the chunk text, keep it as-is. 
    The sections should include metadata that will help increase the score of relevant documents when user sends a question about miles hacking. 

	These sections must be included:
	1. overview
	2. eligibilty_income
	3. annual_fee
	4. earn_rates_and_structure
	5. eligible_transactions_for_max_miles
	- what MCC is eligible to earn max amount of miles
	- what mode of payment is required to earn max amount of miles (physical, contactless, etc)
	6. bank_miles_programme_details
	7. other_perks
    
    Metadatas that you must include, feel free to add other metadata that will help increase the relevance of user questions:
    1. card_name
    2. card_acronyms
    For example, 
    - UOB Visa Signature -> UOB VS
    - UOB Preferred Platinum Visa -> UOB PPV
    3. keywords (that will help for RAG)

	Furthermore, help to tidy up the texts to increase RAG relevant matches.
    1. For tables, re-write them as text with explanation.

    Therefore, this is the final chunk text:
    # CHUNK <section_file_name.md>
    ## SECTION <name>
    ### METADATA
    <metadata-name>: <metadata-info>
    <metadata-name>: <metadata-info>
    <metadata-name>: <metadata-info>
    ----------
    <chunk text that has been tidied>
    ----------
    
    # CHUNK <section_file_name.md>
    # SECTION <name>
    ### METADATA
    <metadata-name>: <metadata-info>
    <metadata-name>: <metadata-info>
    <metadata-name>: <metadata-info>
    ----------
    <chunk text that has been tidied>

    Output your response in JSON. In the following format:
    [{ "id": "<section_file_name_with_no_extension>", "chunk_text": "" }]
	`

	resp, err := client.Responses.New(context.Background(), responses.ResponseNewParams{
		Input: responses.ResponseNewParamsInputUnion{
			OfInputItemList: responses.ResponseInputParam{
				{OfMessage: &responses.EasyInputMessageParam{
					Role:    responses.EasyInputMessageRoleSystem,
					Content: responses.EasyInputMessageContentUnionParam{OfString: openai.String(prompt)},
				}},
				{OfMessage: &responses.EasyInputMessageParam{
					Role:    responses.EasyInputMessageRoleUser,
					Content: responses.EasyInputMessageContentUnionParam{OfString: openai.String(markdown)},
				}},
			},
		},
		Model: openai.ChatModelGPT5Mini,
	})
	if err != nil {
		return "", err
	}
	return resp.OutputText(), nil
}

func getEmbeddingsFromLlm(client *openai.Client, str string) ([]openai.Embedding, error) {
	resp, err := client.Embeddings.New(context.Background(), openai.EmbeddingNewParams{
		Input: openai.EmbeddingNewParamsInputUnion{
			OfString: openai.String(str),
		},
		Model: openai.EmbeddingModelTextEmbedding3Large,
	})
	if err != nil {
		return nil, err
	}
	return resp.Data, nil
}
