package tools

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
func TestOpen(t *testing.T) {
	got, err := Open(context.Background(), "https://www.bilibili.com")
	if err != nil {
		t.Errorf("Open() error = %v", err)
		return
	}
	fmt.Println(got)
}
