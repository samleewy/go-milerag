package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/joho/godotenv"
	"github.com/openai/openai-go/v3"
	"github.com/pinecone-io/go-pinecone/v5/pinecone"
	"samleewy.com/milerag/internal/conversionutils"
	"samleewy.com/milerag/internal/llmutils"
)

func main() {
	godotenv.Load("../../.env")

	openaiClient := openai.NewClient()
	pc, err := pinecone.NewClient(pinecone.NewClientParams{
		ApiKey: os.Getenv("PINECONE_API_KEY"),
	})
	if err != nil {
		log.Fatalf("unable to initialize pinecone client: %v", err)
	}
	idx, err := pc.DescribeIndex(context.Background(), "go-milerag")
	if err != nil {
		log.Fatalf("Failed to describe index \"%v\": %v", idx.Name, err)
	}

	idxConnection, err := pc.Index(pinecone.NewIndexConnParams{Host: idx.Host})
	if err != nil {
		log.Fatalf("Failed to create IndexConnection for Host: %v: %v", idx.Host, err)
	}

	scanner := bufio.NewScanner(os.Stdin)
	fmt.Print("Enter query: ")
	scanner.Scan()
	query := scanner.Text()

	embeddings, err := llmutils.GetEmbeddingsFromLlm(&openaiClient, []string{query})
	if err != nil {
		log.Fatalf("unable to get embeddings from llm: %v", err)
	}
	vectors := embeddings[0].Embedding

	res, err := idxConnection.QueryByVectorValues(context.Background(), &pinecone.QueryByVectorValuesRequest{
		Vector:          conversionutils.Float64ToFloat32(vectors),
		TopK:            10,
		IncludeMetadata: true,
	})
	if err != nil {
		log.Fatalf("unable to query by vector values from pinecone: %v", err)
	}

	log.Printf("Top k for query: '%s'", query)
	var topKContextStringBuilder strings.Builder

	for idx, match := range res.Matches {
		metadata := fmt.Sprintf("#%d: ID: %s, Score: %f", idx+1, match.Vector.Id, match.Score)
		log.Printf("%s", metadata)
		if match.Vector.Metadata != nil {
			chunkText := match.Vector.Metadata.Fields["chunk_text"].GetStringValue()
			topKContextStringBuilder.WriteString(metadata)
			topKContextStringBuilder.WriteString("\n")
			topKContextStringBuilder.WriteString(chunkText)
			topKContextStringBuilder.WriteString("\n\n")
		}
	}

	prompt := fmt.Sprintf(`
	You are a friendly mile hacking expert assistant. Your objective is to maximise the amount of miles users can earn from their credit card spendings.
    Chunks of documents relating to the credit card will be given to you below, helping you in your decision making process while giving recommendations
    or answering user questions.

    If decision making is unclear due to missing information, please proceed to ask user to fill in the missing information.
    If user asks for card recommendations (and/or with their spendings), your goal is to recommend them the highest miles per dollar (mpd) card catered to their spending.
    Earning 0.4mpd (miles per dollar) is generally frown upon, the main goal is to earn 4mpd or higher.
    Highlight any gotchas and assumptions to the users when giving recommendations.

    When giving card recommendations on spendings, be clear about your miles calculation.

    Based off the user's queries, here are the documents we have extracted that are most relevant:

	%s
	`, topKContextStringBuilder.String())

	openaiResponse, err := llmutils.SendOpenAiResponse(&openaiClient, prompt, query)
	if err != nil {
		log.Fatalf("unable to send open ai response: %v", err)
	}

	log.Printf("openAI response:\n%s", openaiResponse)
}
