package indexer

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/cloudwego/eino/schema"
	"github.com/xiao9878/TenderCatgirl/config"
	"github.com/xiao9878/TenderCatgirl/internal/llm/embedding"
	"github.com/xiao9878/TenderCatgirl/logger"
)

func init() {
	config.Init()
	logger.Init(false)
}
func TestStore(t *testing.T) {
	embedding, err := embedding.GetEmbedding()
	if err != nil {
		t.Fatal(err)
	}
	got, err := Store(context.Background(), embedding, []*schema.Document{
		{
			ID:      "1",
			Content: "waddaw2211",
			MetaData: map[string]any{
				"user": "123",
				"time": time.Now(),
			},
		},
	})
	fmt.Println(got, err)
}
