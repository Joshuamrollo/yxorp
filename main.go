package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

func main() {
	// creating channel/blocking queue for logging 
	auditChan := make(chan string, 100)
	var workerWg sync.WaitGroup

	// creating workers to handle the log channel 
	StartWorkerPool(3, auditChan, &workerWg)

	// creating rate limiter and request handler 
	limiter := NewLimiter(5)
	proxyHandler, err := NewProxyHandler("http://localhost:8081", auditChan, limiter)
	if err != nil {
		log.Fatalf("Failed to initialize proxy: %v", err)
	}

	server := &http.Server{
		Addr:    ":8080",
		Handler: proxyHandler,
	}

	// starting goroutine to handle graceful shutdown 
	go func() {
		// waits for command like ctrl c
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		<-sigChan

		log.Println("Shutting down server...")

		// stop accepting requests, finish remaining requests, if reqs take more than 10s exit 
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(ctx); err != nil {
			log.Printf("HTTP shutdown error: %v", err)
		}

		// close channel then wait for workers to finish writing logs then exit
		close(auditChan)
		workerWg.Wait() 
		log.Println("All logs processed. Exit.")
		os.Exit(0)
	}()

	// start server
	log.Printf("Zero-Trust Proxy starting on %s", server.Addr)
	if err := server.ListenAndServe(); err != http.ErrServerClosed {
		log.Fatalf("HTTP server failed: %v", err)
	}
}