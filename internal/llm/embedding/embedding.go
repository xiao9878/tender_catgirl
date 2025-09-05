package embedding

import (
	"context"
	"fmt"

	"github.com/cloudwego/eino/components/embedding"
	"github.com/spf13/viper"
	"github.com/xiao9878/TenderCatgirl/consts"
)

func GetEmbedding() (embedding.Embedder, error) {
	switch viper.GetString("llm.model_type") {
	case consts.Openai:
		return GetOpenAIEmbedding()
	case consts.Deepseek:
		return nil, nil
	case consts.Ollama:
		return GetOllamaEmbedding()
	case consts.Ark:
		return GetArkEmbedding()
	default:
		return nil, fmt.Errorf("unsupported llm model: %s", viper.GetString("llm.model"))
	}
}

func Embedding(ctx context.Context, text []string) ([][]float64, error) {
	embedder, err := GetEmbedding()
	if err != nil {
		return nil, err
	}
	return embedder.EmbedStrings(ctx, text)
}
