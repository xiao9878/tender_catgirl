package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/xiao9878/TenderCatgirl/config"
	"github.com/xiao9878/TenderCatgirl/internal/llm/embedding"
	"github.com/xiao9878/TenderCatgirl/internal/llm/indexer"
	"github.com/xiao9878/TenderCatgirl/logger"
)

func main() {
	//cmd.Execute()
	embedding, err := embedding.GetEmbedding()
	if err != nil {
		log.Fatalf(err.Error())
	}
	got, err := indexer.Store(context.Background(), embedding, []*schema.Document{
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

func init() {
	config.Init()
	logger.Init(false)
}
