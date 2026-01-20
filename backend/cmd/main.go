package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/kubefence/kubefence/internal/api"
	"github.com/kubefence/kubefence/internal/config"
)

func main() {
	var port int
	var mode string
	flag.IntVar(&port, "port", 8080, "Port to run API server on")
	flag.StringVar(&mode, "mode", "api", "Mode to run: api or webhook")
	flag.Parse()

	switch mode {
	case "api":
		runAPIServer(port)
	case "webhook":
		runWebhookServer()
	default:
		fmt.Printf("Unknown mode: %s. Use 'api' or 'webhook'\n", mode)
		os.Exit(1)
	}
}

func runAPIServer(port int) {
	cfg := config.Load()
	server := api.NewServer(cfg)

	fmt.Printf("Starting KubeFence API server on port %d\n", port)
	
	// Graceful shutdown
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		<-
sigChan
		fmt.Println("Shutting down API server...")
		os.Exit(0)
	}()

	server.Start("0.0.0.0", port)
}

func runWebhookServer() {
	// Simple webhook server that logs requests for testing
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		log.Printf("Webhook received: %s %s %s", r.Method, r.URL.Path, string(body))
		
		// Simple validation response
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `{"allowed": true, "message": "Request allowed"}`)
	})

	server := &http.Server{
		Addr:    ":9443",
		Handler:  handler,
		ReadTimeout: 15 * time.Second,
		WriteTimeout: 15 * time.Second,
	}

	fmt.Println("Starting KubeFence webhook server on port 9443")
	
	// Graceful shutdown
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		<-sigChan
		fmt.Println("Shutting down webhook server...")
		os.Exit(0)
	}()

	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Webhook server failed: %v", err)
	}
}
