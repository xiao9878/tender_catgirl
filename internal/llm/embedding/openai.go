package embedding

import (
	"context"

	"github.com/cloudwego/eino-ext/components/embedding/openai"
	"github.com/spf13/viper"
)

func GetOpenAIEmbedding() (*openai.Embedder, error) {
	a := 1
	embedder, err := openai.NewEmbedder(context.Background(), &openai.EmbeddingConfig{
		APIKey:     viper.GetString("openai.api_key"),
		Model:      viper.GetString("openai.model"),
		Dimensions: &a,
		Timeout:    0,
	})
	if err != nil {
		return nil, err
	}
	return embedder, nil
}
