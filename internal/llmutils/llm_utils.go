package llmutils

import (
	"context"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/responses"
)

func GetEmbeddingsFromLlm(client *openai.Client, str string) ([]openai.Embedding, error) {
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

func SendOpenAiResponse(client *openai.Client, system string, user string) (string, error) {
	resp, err := client.Responses.New(context.Background(), responses.ResponseNewParams{
		Input: responses.ResponseNewParamsInputUnion{
			OfInputItemList: responses.ResponseInputParam{
				{OfMessage: &responses.EasyInputMessageParam{
					Role:    responses.EasyInputMessageRoleSystem,
					Content: responses.EasyInputMessageContentUnionParam{OfString: openai.String(system)},
				}},
				{OfMessage: &responses.EasyInputMessageParam{
					Role:    responses.EasyInputMessageRoleUser,
					Content: responses.EasyInputMessageContentUnionParam{OfString: openai.String(user)},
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
