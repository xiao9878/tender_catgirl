package indexer

import (
	"context"
	"fmt"

	"github.com/cloudwego/eino/components/embedding"
	"github.com/cloudwego/eino/components/indexer"
	"github.com/cloudwego/eino/schema"
	"github.com/spf13/viper"
	"github.com/xiao9878/TenderCatgirl/consts"
	"github.com/xiao9878/TenderCatgirl/logger"
	"go.uber.org/zap"
)

func GetIndexer(embedding embedding.Embedder) (indexer.Indexer, error) {
	switch viper.GetString("db.driver") {
	case consts.Qdrant:
		return nil, nil
	case consts.Milvus:
		return GetMilvusIndexer(embedding)
	default:
		return nil, fmt.Errorf("unsupported db driver: %s", viper.GetString("db.driver"))
	}
}

func Store(ctx context.Context, embedding embedding.Embedder, documents []*schema.Document) ([]string, error) {
	i, err := GetIndexer(embedding)
	if err != nil || i == nil {
		logger.L().Error("get indexer failed", zap.Error(err))
		return nil, err
	}
	return i.Store(ctx, documents)
}
