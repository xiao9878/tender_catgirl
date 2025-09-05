package embedding

import (
	"context"
	"fmt"
	"testing"

	"github.com/xiao9878/TenderCatgirl/config"
	"github.com/xiao9878/TenderCatgirl/logger"
)

func init() {
	config.Init()
	logger.Init(false)
}
func TestGetEmbedding(t *testing.T) {
	got, err := Embedding(context.Background(), []string{"你好"})
	if err != nil {
		t.Errorf("GetEmbedding() error = %v", err)
		return
	}
	fmt.Printf("%v", got)
}
