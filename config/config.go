package config

import (
	"errors"
	"log"

	"github.com/spf13/viper"
)

type Config struct {
}

type App struct {
	Port int
	Name string
	Host string
}

type name struct {
}

func Init() {
	// 1. 设置配置文件名（无扩展名）
	viper.SetConfigName("config")

	// 2. 设置配置文件路径（可多个）
	viper.AddConfigPath(".")
	viper.AddConfigPath("../../../")
	viper.SetConfigType("yaml")

	// 3. 设置环境变量前缀
	viper.SetEnvPrefix("MYAPP")
	viper.AutomaticEnv() // 自动绑定环境变量

	// 4. 读取配置文件
	if err := viper.ReadInConfig(); err != nil {
		var configFileNotFoundError viper.ConfigFileNotFoundError
		if errors.As(err, &configFileNotFoundError) {
			log.Println("No config file found, using defaults/environment variables")
		}
	}
}
