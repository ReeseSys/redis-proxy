package proxy

import (
	"context"
	"fmt"
	"net"
	"testing"

	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
)

func TestPSetExCommand_Integration(t *testing.T) {
	// Assumes redis-proxy is running on :16379
	// Assumes a Redis server is running on localhost:6379
	proxyAddr := "localhost:16379"
	redisAddr := "localhost:6379"

	// Connect to the proxy
	conn, err := net.Dial("tcp", proxyAddr)
	if err != nil {
		t.Fatalf("Failed to connect to redis-proxy: %v", err)
	}
	defer conn.Close()

	// Send PSETEX command to the proxy
	key := "mykey_integration"
	value := "myvalue_integration"
	expiration := 1000 // 1 second
	cmd := fmt.Sprintf("*4\r\n$6\r\nPSETEX\r\n$%d\r\n%s\r\n$%d\r\n%d\r\n$%d\r\n%s\r\n", len(key), key, len(fmt.Sprintf("%d", expiration)), expiration, len(value), value)
	_, err = conn.Write([]byte(cmd))
	assert.NoError(t, err)

	// Read the response from the proxy
	buf := make([]byte, 1024)
	n, err := conn.Read(buf)
	assert.NoError(t, err)
	assert.Equal(t, "+OK\r\n", string(buf[:n]))

	// Connect to the real Redis server to verify
	rdb := redis.NewClient(&redis.Options{
		Addr: redisAddr,
	})
	defer rdb.Close()

	// Check if the key exists
	val, err := rdb.Get(context.Background(), key).Result()
	assert.NoError(t, err)
	assert.Equal(t, value, val)

	// Check the expiration
	ttl, err := rdb.PTTL(context.Background(), key).Result()
	assert.NoError(t, err)
	assert.InDelta(t, expiration, ttl.Milliseconds(), 50) // Allow 50ms delta

	// Clean up the key
	rdb.Del(context.Background(), key)
}

func TestMGetCommand_Integration(t *testing.T) {
	// Assumes redis-proxy is running on :16379
	// Assumes a Redis server is running on localhost:6379
	proxyAddr := "localhost:16379"
	redisAddr := "localhost:6379"

	// Connect to the real Redis server to set up the data
	rdb := redis.NewClient(&redis.Options{
		Addr: redisAddr,
	})
	defer rdb.Close()

	key1 := "mykey1_integration"
	value1 := "myvalue1_integration"
	key2 := "mykey2_integration"
	value2 := "myvalue2_integration"
	rdb.Set(context.Background(), key1, value1, 0)
	rdb.Set(context.Background(), key2, value2, 0)
	defer rdb.Del(context.Background(), key1, key2)

	// Connect to the proxy
	conn, err := net.Dial("tcp", proxyAddr)
	if err != nil {
		t.Fatalf("Failed to connect to redis-proxy: %v", err)
	}
	defer conn.Close()

	// Send MGET command to the proxy
	cmd := fmt.Sprintf("*3\r\n$4\r\nMGET\r\n$%d\r\n%s\r\n$%d\r\n%s\r\n", len(key1), key1, len(key2), key2)
	_, err = conn.Write([]byte(cmd))
	assert.NoError(t, err)

	// Read the response from the proxy
	buf := make([]byte, 1024)
	n, err := conn.Read(buf)
	assert.NoError(t, err)

	expectedResponse := fmt.Sprintf("*2\r\n$%d\r\n%s\r\n$%d\r\n%s\r\n", len(value1), value1, len(value2), value2)
	assert.Equal(t, expectedResponse, string(buf[:n]))
}

