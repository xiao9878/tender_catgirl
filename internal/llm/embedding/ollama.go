package embedding

import (
	"context"
	"log"
	"time"

	"github.com/cloudwego/eino-ext/components/embedding/ollama"
	"github.com/spf13/viper"
)

func GetOllamaEmbedding() (*ollama.Embedder, error) {
	ctx := context.Background()
	embedder, err := ollama.NewEmbedder(ctx, &ollama.EmbeddingConfig{
		BaseURL: viper.GetString("ollama.base_url"),
		Model:   viper.GetString("ollama.model"),
		Timeout: 10 * time.Second,
	})
	if err != nil {
		log.Fatalf("NewEmbedder of ollama error: %v", err)
		return nil, err
	}
	return embedder, nil
}
