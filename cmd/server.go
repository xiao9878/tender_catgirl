package cmd

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"github.com/xiao9878/TenderCatgirl/logger"
	"github.com/xiao9878/TenderCatgirl/router"
	"go.uber.org/zap"
)

var serverCmd = &cobra.Command{
	Use:   "server",
	Short: "Start the server",
	RunE: func(cmd *cobra.Command, args []string) error {
		logger.Init(false)
		fmt.Println("Starting server...")
		router := router.InitRouter()
		srv := &http.Server{
			Addr:    fmt.Sprintf(":%v", viper.GetInt("app.port")),
			Handler: router,
		}
		// 启动服务
		go func() {
			if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
				logger.L().Error("listen: %s\n", zap.Error(err))
			}
		}()
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
		<-quit
		logger.L().Info("release Cache Lock ...")
		logger.L().Info("Shutdown Server ...")
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := srv.Shutdown(ctx); err != nil {
			logger.L().Error("Server Shutdown:", zap.Error(err))
			return err
		}
		logger.L().Info("Server exiting")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(serverCmd)
}
