package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/wildbyteai/vps-proxy-kit/internal/subscription"
)

func main() {
	configPath := flag.String("config", "/etc/vps-proxy/config.json", "path to JSON configuration")
	flag.Parse()
	command := "serve"
	if flag.NArg() > 0 {
		command = flag.Arg(0)
	}

	cfg, err := subscription.LoadConfig(*configPath)
	if err != nil {
		log.Fatal(err)
	}
	bundle, err := subscription.NewBundle(cfg)
	if err != nil {
		log.Fatal(err)
	}

	switch command {
	case "check":
		data, _ := json.MarshalIndent(cfg.Summary(), "", "  ")
		fmt.Println(string(data))
	case "render-clash":
		data, _ := bundle.Clash()
		_, _ = os.Stdout.Write(data)
	case "render-vless":
		data, _ := bundle.VLESS()
		_, _ = os.Stdout.Write(data)
	case "serve":
		serve(cfg.Listen, subscription.NewHandler(bundle))
	default:
		log.Fatalf("unknown command %q; use serve, check, render-clash, or render-vless", command)
	}
}

func serve(address string, handler http.Handler) {
	server := &http.Server{
		Addr:              address,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       30 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = server.Shutdown(shutdownCtx)
	}()

	log.Printf("vps-proxy-sub listening on %s", address)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
