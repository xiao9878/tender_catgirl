package tools

import (
	"context"
	"fmt"

	"github.com/cloudwego/eino-ext/components/tool/browseruse"
)

func Open(ctx context.Context, url string) (*browseruse.ToolResult, error) {
	but, err := browseruse.NewBrowserUseTool(ctx, &browseruse.Config{})
	if err != nil {
		return nil, fmt.Errorf("new browser use tool failed: %w", err)
	}
	result, err := but.Execute(&browseruse.Param{
		Action: browseruse.ActionGoToURL,
		URL:    &url,
	})
	if err != nil {
		return nil, fmt.Errorf("execute browser use tool failed: %w", err)
	}
	but.Cleanup()
	return result, nil
}
