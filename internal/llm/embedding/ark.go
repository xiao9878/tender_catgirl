package embedding

import (
	"context"

	"github.com/cloudwego/eino-ext/components/embedding/ark"
	"github.com/spf13/viper"
)

func GetArkEmbedding() (*ark.Embedder, error) {
	emb, err := ark.NewEmbedder(context.Background(), &ark.EmbeddingConfig{
		BaseURL: viper.GetString("llm.ark..base_url"),
		APIKey:  viper.GetString("llm.ark.api_key"),
		Model:   viper.GetString("llm.ark..model"),
	})
	if err != nil {
		return nil, err
	}
	return emb, nil
}
