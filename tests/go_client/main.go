package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/redis/go-redis/v9"
)

func main() {
	proxyAddr := os.Getenv("REDIS_PROXY_ADDR")
	if proxyAddr == "" {
		proxyAddr = "localhost:16379" // Default value
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle Ctrl+C
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigChan
		fmt.Println("\nReceived interrupt, shutting down...")
		cancel()
	}()

	// Connect to the redis-proxy
	rdb := redis.NewClient(&redis.Options{
		Addr: proxyAddr,
	})

	// Ping the proxy to check the connection
	pong, err := rdb.Ping(ctx).Result()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to connect to redis-proxy at %s: %v\n", proxyAddr, err)
		os.Exit(1)
	}
	fmt.Printf("Connected to redis-proxy at %s: %s\n", proxyAddr, pong)

	streamName := "go-client-stream"
	lastID := "0-0" // Start from the beginning

	fmt.Printf("\n--- Waiting for messages on stream '%s' (press Ctrl+C to exit) ---\n", streamName)

	for {
		xreadArgs := &redis.XReadArgs{
			Streams: []string{streamName, lastID},
			Count:   1,
			Block:   5 * time.Second, // Block for 5 seconds
		}

		streams, err := rdb.XRead(ctx, xreadArgs).Result()
		if err != nil {
			if err == context.Canceled {
				break
			}
			if err == redis.Nil {
				// Timeout, just try again, but check context for cancellation
				select {
				case <-ctx.Done():
					break // Exit if context is cancelled
				default:
					continue // Just continue to the next loop iteration
				}
			}
			fmt.Fprintf(os.Stderr, "XREAD failed: %v\n", err)
			time.Sleep(1 * time.Second) // Wait a bit before retrying on error
			continue
		}

		for _, stream := range streams {
			for _, message := range stream.Messages {
				fmt.Printf("Received message:\n")
				fmt.Printf("  Stream: %s\n", stream.Stream)
				fmt.Printf("  ID: %s\n", message.ID)
				fmt.Printf("  Values: %v\n", message.Values)
				lastID = message.ID
			}
		}
	}

	fmt.Println("Client shut down.")
}
