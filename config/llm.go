package config

import (
	"fmt"

	"github.com/spf13/viper"
	"github.com/xiao9878/TenderCatgirl/consts"
)

type LlmConfig struct {
	Model   string `mapstructure:"model"`
	ApiKey  string `mapstructure:"api_key"`
	BaseURL string `mapstructure:"base_url"`
}

func GetLlmConfig() (LlmConfig, error) {
	switch viper.GetString("llm.model_type") {
	case consts.Openai:
		return LlmConfig{
			Model:   viper.GetString("llm.openai.model"),
			ApiKey:  viper.GetString("llm.openai.api_key"),
			BaseURL: viper.GetString("llm.openai.base_url"),
		}, nil
	case consts.Deepseek:
		return LlmConfig{
			Model:   viper.GetString("llm.deepseek.model"),
			ApiKey:  viper.GetString("llm.deepseek.api_key"),
			BaseURL: viper.GetString("llm.deepseek.base_url"),
		}, nil
	case consts.Ollama:
		return LlmConfig{
			Model:   viper.GetString("llm.ollama.model"),
			ApiKey:  viper.GetString("llm.ollama.api_key"),
			BaseURL: viper.GetString("llm.ollama.base_url"),
		}, nil
	default:
		return LlmConfig{}, fmt.Errorf("unsupported llm model type: %s", viper.GetString("llm.model_type"))
	}
}
