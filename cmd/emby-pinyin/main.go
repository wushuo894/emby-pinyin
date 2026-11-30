package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/wushuo894/emby-pinyin/internal/app"
)

// main 负责读取端口、初始化应用并在收到系统信号后优雅退出。
func main() {
	defaultPort := os.Getenv("PORT")
	if defaultPort == "" {
		defaultPort = "9198"
	}
	port := flag.String("port", defaultPort, "HTTP 服务端口")
	flag.Parse()
	application, err := app.New()
	if err != nil {
		fmt.Fprintf(os.Stderr, "初始化失败: %v\n", err)
		os.Exit(1)
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	if err := application.ListenAndServe(ctx, *port); err != nil {
		fmt.Fprintf(os.Stderr, "服务退出: %v\n", err)
		os.Exit(1)
	}
}
