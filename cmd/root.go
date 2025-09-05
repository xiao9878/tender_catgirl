package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"github.com/xiao9878/TenderCatgirl/config"
)

var rootCmd = &cobra.Command{
	Use:   "myapp",
	Short: "MyApp is a simple CLI application",
	Long: `MyApp is a sample application to demonstrate 
how to build CLI apps with Cobra`,
	Run: func(cmd *cobra.Command, args []string) {
		config.Init()
		allSettings := viper.AllSettings()

		fmt.Println("Current configuration:")

		for key, value := range allSettings {
			fmt.Printf("  %s: %v\n", key, value)
		}
	},
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	os.Exit(0)
}
