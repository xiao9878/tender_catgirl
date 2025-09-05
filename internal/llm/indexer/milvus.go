package indexer

import (
	"context"
	"fmt"

	"github.com/cloudwego/eino-ext/components/indexer/milvus"
	"github.com/cloudwego/eino/components/embedding"
	"github.com/milvus-io/milvus-sdk-go/v2/client"
	"github.com/milvus-io/milvus-sdk-go/v2/entity"
	"github.com/spf13/viper"
)

func GetMilvusIndexer(embedding embedding.Embedder) (*milvus.Indexer, error) {
	ctx := context.Background()
	cli, err := client.NewClient(ctx, client.Config{
		Address:  fmt.Sprintf("%s:%d", viper.GetString("db.host"), viper.GetInt("db.port")),
		Username: viper.GetString("db.username"),
		Password: viper.GetString("db.password"),
	})
	if err != nil {
		return nil, err
	}
	var fields = []*entity.Field{
		{
			Name:     "id",
			DataType: entity.FieldTypeVarChar,
			TypeParams: map[string]string{
				"max_length": "255",
			},
			PrimaryKey: true,
		},
		{
			Name:     "vector", // 确保字段名匹配
			DataType: entity.FieldTypeBinaryVector,
			TypeParams: map[string]string{
				"dim": "30000",
			},
		},
		{
			Name:     "content",
			DataType: entity.FieldTypeVarChar,
			TypeParams: map[string]string{
				"max_length": "8192",
			},
		},
		{
			Name:     "metadata",
			DataType: entity.FieldTypeJSON,
		},
	}
	return milvus.NewIndexer(ctx, &milvus.IndexerConfig{
		Client:    cli,
		Embedding: embedding,
		Fields:    fields,
	})
}
