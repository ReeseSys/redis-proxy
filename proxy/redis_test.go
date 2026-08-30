package proxy

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/go-redis/redismock/v9"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
)

// Helper function to create a clean connection state for testing
// 用于测试的辅助函数，创建干净的连接状态
func newTestState() *connectionState {
	return &connectionState{
		inTransaction: false,
		queuedCmds:    nil,
		watchedKeys:   nil,
	}
}

func TestPSetExCommand(t *testing.T) {
	db, mock := redismock.NewClientMock()

	server := &Server{
		client: db,
	}

	// Test case 1: Successful PSETEX
	t.Run("Successful PSETEX", func(t *testing.T) {
		cmd := []string{"PSETEX", "mykey", "1000", "myvalue"}
		mock.ExpectSet("mykey", "myvalue", 1000*time.Millisecond).SetVal("OK")

		response, err := server.handleCommand(context.Background(), cmd, newTestState())
		assert.NoError(t, err)
		assert.Equal(t, "+OK\r\n", string(response))
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	// Test case 2: PSETEX with wrong number of arguments
	t.Run("PSETEX with wrong number of arguments", func(t *testing.T) {
		cmd := []string{"PSETEX", "mykey", "1000"}
		_, err := server.handleCommand(context.Background(), cmd, newTestState())
		assert.Error(t, err)
		assert.Equal(t, "ERR wrong number of arguments for 'PSETEX' command", err.Error())
	})

	// Test case 3: PSETEX with invalid expiration
	t.Run("PSETEX with invalid expiration", func(t *testing.T) {
		cmd := []string{"PSETEX", "mykey", "not-a-number", "myvalue"}
		_, err := server.handleCommand(context.Background(), cmd, newTestState())
		assert.Error(t, err)
		assert.Equal(t, "ERR value is not an integer or out of range", err.Error())
	})

	// Test case 4: Redis error
	t.Run("Redis error", func(t *testing.T) {
		cmd := []string{"PSETEX", "mykey", "1000", "myvalue"}
		mock.ExpectSet("mykey", "myvalue", 1000*time.Millisecond).SetErr(fmt.Errorf("redis error"))

		_, err := server.handleCommand(context.Background(), cmd, newTestState())
		assert.Error(t, err)
		assert.Equal(t, "redis error", err.Error())
		assert.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestMGetCommand(t *testing.T) {
	db, mock := redismock.NewClientMock()

	server := &Server{
		client: db,
	}

	// Test case 1: Successful MGET
	t.Run("Successful MGET", func(t *testing.T) {
		cmd := []string{"MGET", "key1", "key2"}
		mock.ExpectMGet("key1", "key2").SetVal([]interface{}{"value1", "value2"})

		response, err := server.handleCommand(context.Background(), cmd, newTestState())
		assert.NoError(t, err)
		assert.Equal(t, "*2\r\n$6\r\nvalue1\r\n$6\r\nvalue2\r\n", string(response))
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	// Test case 2: MGET with one key not found
	t.Run("MGET with one key not found", func(t *testing.T) {
		cmd := []string{"MGET", "key1", "nonexistentkey"}
		mock.ExpectMGet("key1", "nonexistentkey").SetVal([]interface{}{"value1", nil})

		response, err := server.handleCommand(context.Background(), cmd, newTestState())
		assert.NoError(t, err)
		assert.Equal(t, "*2\r\n$6\r\nvalue1\r\n$-1\r\n", string(response))
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	// Test case 3: MGET with wrong number of arguments
	t.Run("MGET with wrong number of arguments", func(t *testing.T) {
		cmd := []string{"MGET"}
		_, err := server.handleCommand(context.Background(), cmd, newTestState())
		assert.Error(t, err)
		assert.Equal(t, "ERR wrong number of arguments for 'MGET' command", err.Error())
	})
}

func TestXAddCommand(t *testing.T) {
	db, mock := redismock.NewClientMock()

	server := &Server{
		client: db,
	}

	// Test case 1: Successful XADD
	t.Run("Successful XADD", func(t *testing.T) {
		cmd := []string{"XADD", "mystream", "*", "field1", "value1"}
		args := &redis.XAddArgs{
			Stream: "mystream",
			ID:     "*",
			Values: map[string]interface{}{"field1": "value1"},
		}
		mock.ExpectXAdd(args).SetVal("1526985054083-0")

		response, err := server.handleCommand(context.Background(), cmd, newTestState())
		assert.NoError(t, err)
		assert.Equal(t, "$15\r\n1526985054083-0\r\n", string(response))
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	// Test case 2: XADD with wrong number of arguments
	t.Run("XADD with wrong number of arguments", func(t *testing.T) {
		cmd := []string{"XADD", "mystream", "*", "field1"}
		_, err := server.handleCommand(context.Background(), cmd, newTestState())
		assert.Error(t, err)
		assert.Equal(t, "ERR wrong number of arguments for 'xadd' command", err.Error())
	})

	// Test case 3: Successful XADD with MAXLEN
	t.Run("Successful XADD with MAXLEN", func(t *testing.T) {
		cmd := []string{"XADD", "mystream", "MAXLEN", "1000", "*", "field1", "value1"}
		args := &redis.XAddArgs{
			Stream: "mystream",
			MaxLen: 1000,
			ID:     "*",
			Values: map[string]interface{}{"field1": "value1"},
		}
		mock.ExpectXAdd(args).SetVal("1526985054083-0")

		response, err := server.handleCommand(context.Background(), cmd, newTestState())
		assert.NoError(t, err)
		assert.Equal(t, "$15\r\n1526985054083-0\r\n", string(response))
		assert.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestXReadCommand(t *testing.T) {
	db, mock := redismock.NewClientMock()

	server := &Server{
		client: db,
	}

	// Test case 1: Successful XREAD
	t.Run("Successful XREAD", func(t *testing.T) {
		cmd := []string{"XREAD", "STREAMS", "mystream", "0-0"}
		mock.ExpectXRead(&redis.XReadArgs{
			Streams: []string{"mystream", "0-0"},
		}).SetVal([]redis.XStream{
			{
				Stream: "mystream",
				Messages: []redis.XMessage{
					{
						ID:     "1526985054083-0",
						Values: map[string]interface{}{"field1": "value1"},
					},
				},
			},
		})

		response, err := server.handleCommand(context.Background(), cmd, newTestState())
		assert.NoError(t, err)
		expectedResponse := "*1\r\n*2\r\n$8\r\nmystream\r\n*1\r\n*2\r\n$15\r\n1526985054083-0\r\n*2\r\n$6\r\nfield1\r\n$6\r\nvalue1\r\n"
		assert.Equal(t, expectedResponse, string(response))
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	// Test case 2: XREAD with wrong number of arguments
	t.Run("XREAD with wrong number of arguments", func(t *testing.T) {
		cmd := []string{"XREAD", "STREAMS", "mystream"}
		_, err := server.handleCommand(context.Background(), cmd, newTestState())
		assert.Error(t, err)
		assert.Equal(t, "ERR wrong number of arguments for 'xread' command", err.Error())
	})

	// Test case 3: XREAD without STREAMS keyword
	t.Run("XREAD without STREAMS keyword", func(t *testing.T) {
		cmd := []string{"XREAD", "mystream", "0-0"}
		_, err := server.handleCommand(context.Background(), cmd, newTestState())
		assert.Error(t, err)
		assert.Equal(t, "ERR wrong number of arguments for 'xread' command", err.Error())
	})

	// Test case 4: Successful XREAD with COUNT and BLOCK
	t.Run("Successful XREAD with COUNT and BLOCK", func(t *testing.T) {
		cmd := []string{"XREAD", "COUNT", "1", "BLOCK", "5000", "STREAMS", "mystream", "0-0"}
		mock.ExpectXRead(&redis.XReadArgs{
			Streams: []string{"mystream", "0-0"},
			Count:   1,
			Block:   5000 * time.Millisecond,
		}).SetVal([]redis.XStream{
			{
				Stream: "mystream",
				Messages: []redis.XMessage{
					{
						ID:     "1526985054083-0",
						Values: map[string]interface{}{"field1": "value1"},
					},
				},
			},
		})

		response, err := server.handleCommand(context.Background(), cmd, newTestState())
		assert.NoError(t, err)
		expectedResponse := "*1\r\n*2\r\n$8\r\nmystream\r\n*1\r\n*2\r\n$15\r\n1526985054083-0\r\n*2\r\n$6\r\nfield1\r\n$6\r\nvalue1\r\n"
		assert.Equal(t, expectedResponse, string(response))
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	// Test case 5: XREAD routed to dedicated streamClient
	t.Run("XREAD routed to streamClient", func(t *testing.T) {
		streamDb, streamMock := redismock.NewClientMock()
		primaryDb, _ := redismock.NewClientMock()

		serverWithStreamPool := &Server{
			client:       primaryDb,
			streamClient: streamDb,
		}

		cmd := []string{"XREAD", "STREAMS", "mystream", "0-0"}
		streamMock.ExpectXRead(&redis.XReadArgs{
			Streams: []string{"mystream", "0-0"},
		}).SetVal([]redis.XStream{
			{
				Stream: "mystream",
				Messages: []redis.XMessage{
					{
						ID:     "1526985054083-0",
						Values: map[string]interface{}{"field1": "value1"},
					},
				},
			},
		})

		response, err := serverWithStreamPool.handleCommand(context.Background(), cmd, newTestState())
		assert.NoError(t, err)
		expectedResponse := "*1\r\n*2\r\n$8\r\nmystream\r\n*1\r\n*2\r\n$15\r\n1526985054083-0\r\n*2\r\n$6\r\nfield1\r\n$6\r\nvalue1\r\n"
		assert.Equal(t, expectedResponse, string(response))
		assert.NoError(t, streamMock.ExpectationsWereMet())
	})

	// Test case 6: Context cancellation aborts XREAD
	t.Run("Context cancellation aborts XREAD", func(t *testing.T) {
		streamDb, streamMock := redismock.NewClientMock()
		serverWithStreamPool := &Server{
			streamClient: streamDb,
		}

		ctx, cancel := context.WithCancel(context.Background())
		cancel() // Cancel immediately

		cmd := []string{"XREAD", "STREAMS", "mystream", "0-0"}
		streamMock.ExpectXRead(&redis.XReadArgs{
			Streams: []string{"mystream", "0-0"},
		}).SetErr(context.Canceled)

		_, err := serverWithStreamPool.handleCommand(ctx, cmd, newTestState())
		assert.Error(t, err)
		assert.Equal(t, context.Canceled, err)
	})
}

func TestXGroupCommand(t *testing.T) {
	db, mock := redismock.NewClientMock()

	server := &Server{
		client: db,
	}

	// Test case 1: Successful XGROUP CREATE
	t.Run("Successful XGROUP CREATE", func(t *testing.T) {
		cmd := []string{"XGROUP", "CREATE", "mystream", "mygroup", "$"}
		mock.ExpectXGroupCreate("mystream", "mygroup", "$").SetVal("OK")

		response, err := server.handleCommand(context.Background(), cmd, newTestState())
		assert.NoError(t, err)
		assert.Equal(t, "+OK\r\n", string(response))
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	// Test case 2: XGROUP with unknown subcommand
	t.Run("XGROUP with unknown subcommand", func(t *testing.T) {
		cmd := []string{"XGROUP", "UNKNOWN", "mystream", "mygroup"}
		_, err := server.handleCommand(context.Background(), cmd, newTestState())
		assert.Error(t, err)
		assert.Equal(t, "ERR unknown subcommand for XGROUP", err.Error())
	})

	// Test case 3: XGROUP CREATE with wrong number of arguments
	t.Run("XGROUP CREATE with wrong number of arguments", func(t *testing.T) {
		cmd := []string{"XGROUP", "CREATE", "mystream", "mygroup"}
		_, err := server.handleCommand(context.Background(), cmd, newTestState())
		assert.Error(t, err)
		assert.Equal(t, "ERR wrong number of arguments for 'xgroup create' command", err.Error())
	})

	// Test case 4: Successful XGROUP SETID
	t.Run("Successful XGROUP SETID", func(t *testing.T) {
		cmd := []string{"XGROUP", "SETID", "mystream", "mygroup", "$"}
		mock.ExpectXGroupSetID("mystream", "mygroup", "$").SetVal("OK")

		response, err := server.handleCommand(context.Background(), cmd, newTestState())
		assert.NoError(t, err)
		assert.Equal(t, "+OK\r\n", string(response))
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	// Test case 5: Successful XGROUP DESTROY
	t.Run("Successful XGROUP DESTROY", func(t *testing.T) {
		cmd := []string{"XGROUP", "DESTROY", "mystream", "mygroup"}
		mock.ExpectXGroupDestroy("mystream", "mygroup").SetVal(1)

		response, err := server.handleCommand(context.Background(), cmd, newTestState())
		assert.NoError(t, err)
		assert.Equal(t, ":1\r\n", string(response))
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	// Test case 6: Successful XGROUP CREATECONSUMER
	t.Run("Successful XGROUP CREATECONSUMER", func(t *testing.T) {
		cmd := []string{"XGROUP", "CREATECONSUMER", "mystream", "mygroup", "myconsumer"}
		mock.ExpectXGroupCreateConsumer("mystream", "mygroup", "myconsumer").SetVal(1)

		response, err := server.handleCommand(context.Background(), cmd, newTestState())
		assert.NoError(t, err)
		assert.Equal(t, ":1\r\n", string(response))
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	// Test case 7: Successful XGROUP DELCONSUMER
	t.Run("Successful XGROUP DELCONSUMER", func(t *testing.T) {
		cmd := []string{"XGROUP", "DELCONSUMER", "mystream", "mygroup", "myconsumer"}
		mock.ExpectXGroupDelConsumer("mystream", "mygroup", "myconsumer").SetVal(1)

		response, err := server.handleCommand(context.Background(), cmd, newTestState())
		assert.NoError(t, err)
		assert.Equal(t, ":1\r\n", string(response))
		assert.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestXReadGroupCommand(t *testing.T) {
	db, mock := redismock.NewClientMock()

	server := &Server{
		client: db,
	}

	// Test case 1: Successful XREADGROUP
	t.Run("Successful XREADGROUP", func(t *testing.T) {
		cmd := []string{"XREADGROUP", "GROUP", "mygroup", "myconsumer", "STREAMS", "mystream", ">"}
		mock.ExpectXReadGroup(&redis.XReadGroupArgs{
			Group:    "mygroup",
			Consumer: "myconsumer",
			Streams:  []string{"mystream", ">"},
		}).SetVal([]redis.XStream{
			{
				Stream: "mystream",
				Messages: []redis.XMessage{
					{
						ID:     "1526985054083-0",
						Values: map[string]interface{}{"field1": "value1"},
					},
				},
			},
		})

		response, err := server.handleCommand(context.Background(), cmd, newTestState())
		assert.NoError(t, err)
		expectedResponse := "*1\r\n*2\r\n$8\r\nmystream\r\n*1\r\n*2\r\n$15\r\n1526985054083-0\r\n*2\r\n$6\r\nfield1\r\n$6\r\nvalue1\r\n"
		assert.Equal(t, expectedResponse, string(response))
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	// Test case 2: XREADGROUP with wrong number of arguments
	t.Run("XREADGROUP with wrong number of arguments", func(t *testing.T) {
		cmd := []string{"XREADGROUP", "GROUP", "mygroup", "myconsumer", "STREAMS"}
		_, err := server.handleCommand(context.Background(), cmd, newTestState())
		assert.Error(t, err)
		assert.Equal(t, "ERR wrong number of arguments for 'xreadgroup' command", err.Error())
	})
}

func TestXAckCommand(t *testing.T) {
	db, mock := redismock.NewClientMock()

	server := &Server{
		client: db,
	}

	// Test case 1: Successful XACK
	t.Run("Successful XACK", func(t *testing.T) {
		cmd := []string{"XACK", "mystream", "mygroup", "1526985054083-0"}
		mock.ExpectXAck("mystream", "mygroup", "1526985054083-0").SetVal(1)

		response, err := server.handleCommand(context.Background(), cmd, newTestState())
		assert.NoError(t, err)
		assert.Equal(t, ":1\r\n", string(response))
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	// Test case 2: XACK with wrong number of arguments
	t.Run("XACK with wrong number of arguments", func(t *testing.T) {
		cmd := []string{"XACK", "mystream", "mygroup"}
		_, err := server.handleCommand(context.Background(), cmd, newTestState())
		assert.Error(t, err)
		assert.Equal(t, "ERR wrong number of arguments for 'xack' command", err.Error())
	})
}

func TestHelloCommand(t *testing.T) {
	server := &Server{
		client: nil,
	}

	// Test case 1: HELLO with default protocol (RESP2)
	t.Run("HELLO with default protocol", func(t *testing.T) {
		cmd := []string{"HELLO"}
		response, err := server.handleCommand(context.Background(), cmd, newTestState())
		assert.NoError(t, err)
		expected := "*14\r\n$6\r\nserver\r\n$5\r\nredis\r\n$7\r\nversion\r\n$5\r\n6.0.0\r\n$5\r\nproto\r\n:2\r\n$2\r\nid\r\n:1\r\n$4\r\nmode\r\n$10\r\nstandalone\r\n$4\r\nrole\r\n$6\r\nmaster\r\n$7\r\nmodules\r\n*0\r\n"
		assert.Equal(t, expected, string(response))
	})

	// Test case 2: HELLO with RESP2
	t.Run("HELLO with RESP2", func(t *testing.T) {
		cmd := []string{"HELLO", "2"}
		response, err := server.handleCommand(context.Background(), cmd, newTestState())
		assert.NoError(t, err)
		expected := "*14\r\n$6\r\nserver\r\n$5\r\nredis\r\n$7\r\nversion\r\n$5\r\n6.0.0\r\n$5\r\nproto\r\n:2\r\n$2\r\nid\r\n:1\r\n$4\r\nmode\r\n$10\r\nstandalone\r\n$4\r\nrole\r\n$6\r\nmaster\r\n$7\r\nmodules\r\n*0\r\n"
		assert.Equal(t, expected, string(response))
	})

	// Test case 3: HELLO with RESP3
	t.Run("HELLO with RESP3", func(t *testing.T) {
		cmd := []string{"HELLO", "3"}
		response, err := server.handleCommand(context.Background(), cmd, newTestState())
		assert.NoError(t, err)
		expected := "*14\r\n$6\r\nserver\r\n$5\r\nredis\r\n$7\r\nversion\r\n$5\r\n6.0.0\r\n$5\r\nproto\r\n:3\r\n$2\r\nid\r\n:1\r\n$4\r\nmode\r\n$10\r\nstandalone\r\n$4\r\nrole\r\n$6\r\nmaster\r\n$7\r\nmodules\r\n*0\r\n"
		assert.Equal(t, expected, string(response))
	})
}

func TestClientCommand(t *testing.T) {
	server := &Server{
		client: nil,
	}

	// Test case 1: CLIENT SETNAME
	t.Run("CLIENT SETNAME", func(t *testing.T) {
		cmd := []string{"CLIENT", "SETNAME", "myapp"}
		response, err := server.handleCommand(context.Background(), cmd, newTestState())
		assert.NoError(t, err)
		assert.Equal(t, "+OK\r\n", string(response))
	})

	// Test case 2: CLIENT GETNAME
	t.Run("CLIENT GETNAME", func(t *testing.T) {
		cmd := []string{"CLIENT", "GETNAME"}
		response, err := server.handleCommand(context.Background(), cmd, newTestState())
		assert.NoError(t, err)
		assert.Equal(t, "$-1\r\n", string(response))
	})

	// Test case 3: CLIENT ID
	t.Run("CLIENT ID", func(t *testing.T) {
		cmd := []string{"CLIENT", "ID"}
		response, err := server.handleCommand(context.Background(), cmd, newTestState())
		assert.NoError(t, err)
		assert.Equal(t, ":1\r\n", string(response))
	})

	// Test case 4: CLIENT LIST
	t.Run("CLIENT LIST", func(t *testing.T) {
		cmd := []string{"CLIENT", "LIST"}
		response, err := server.handleCommand(context.Background(), cmd, newTestState())
		assert.NoError(t, err)
		expected := "$136\r\nid=1 addr=127.0.0.1:6379 name= age=0 idle=0 flags=N db=0 sub=0 psub=0 multi=-1 qbuf=0 qbuf-free=0 obl=0 oll=0 omem=0 events=r cmd=client\r\n"
		assert.Equal(t, expected, string(response))
	})

	// Test case 5: CLIENT KILL
	t.Run("CLIENT KILL", func(t *testing.T) {
		cmd := []string{"CLIENT", "KILL", "127.0.0.1:6379"}
		response, err := server.handleCommand(context.Background(), cmd, newTestState())
		assert.NoError(t, err)
		assert.Equal(t, "+OK\r\n", string(response))
	})

	// Test case 6: CLIENT PAUSE
	t.Run("CLIENT PAUSE", func(t *testing.T) {
		cmd := []string{"CLIENT", "PAUSE", "1000"}
		response, err := server.handleCommand(context.Background(), cmd, newTestState())
		assert.NoError(t, err)
		assert.Equal(t, "+OK\r\n", string(response))
	})

	// Test case 7: CLIENT REPLY ON
	t.Run("CLIENT REPLY ON", func(t *testing.T) {
		cmd := []string{"CLIENT", "REPLY", "ON"}
		response, err := server.handleCommand(context.Background(), cmd, newTestState())
		assert.NoError(t, err)
		assert.Equal(t, "+OK\r\n", string(response))
	})

	// Test case 8: CLIENT REPLY with invalid mode
	t.Run("CLIENT REPLY with invalid mode", func(t *testing.T) {
		cmd := []string{"CLIENT", "REPLY", "INVALID"}
		_, err := server.handleCommand(context.Background(), cmd, newTestState())
		assert.Error(t, err)
		assert.Equal(t, "ERR syntax error", err.Error())
	})

	// Test case 9: CLIENT SETINFO
	t.Run("CLIENT SETINFO", func(t *testing.T) {
		cmd := []string{"CLIENT", "SETINFO", "lib-name", "mylib"}
		response, err := server.handleCommand(context.Background(), cmd, newTestState())
		assert.NoError(t, err)
		assert.Equal(t, "+OK\r\n", string(response))
	})

	// Test case 10: CLIENT with unknown subcommand
	t.Run("CLIENT with unknown subcommand", func(t *testing.T) {
		cmd := []string{"CLIENT", "UNKNOWN"}
		_, err := server.handleCommand(context.Background(), cmd, newTestState())
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "ERR unknown subcommand")
	})

	// Test case 11: CLIENT with no subcommand
	t.Run("CLIENT with no subcommand", func(t *testing.T) {
		cmd := []string{"CLIENT"}
		_, err := server.handleCommand(context.Background(), cmd, newTestState())
		assert.Error(t, err)
		assert.Equal(t, "ERR wrong number of arguments for 'client' command", err.Error())
	})

	// Test case 12: CLIENT SETNAME with wrong arguments
	t.Run("CLIENT SETNAME with wrong arguments", func(t *testing.T) {
		cmd := []string{"CLIENT", "SETNAME"}
		_, err := server.handleCommand(context.Background(), cmd, newTestState())
		assert.Error(t, err)
		assert.Equal(t, "ERR wrong number of arguments for 'client setname' command", err.Error())
	})
}

func TestPExpireCommand(t *testing.T) {
	db, mock := redismock.NewClientMock()

	server := &Server{
		client: db,
	}

	// Test case 1: Successful PEXPIRE
	t.Run("Successful PEXPIRE", func(t *testing.T) {
		cmd := []string{"PEXPIRE", "mykey", "5000"}
		mock.ExpectPExpire("mykey", 5000*time.Millisecond).SetVal(true)

		response, err := server.handleCommand(context.Background(), cmd, newTestState())
		assert.NoError(t, err)
		assert.Equal(t, ":1\r\n", string(response))
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	// Test case 2: PEXPIRE with wrong number of arguments
	t.Run("PEXPIRE with wrong number of arguments", func(t *testing.T) {
		cmd := []string{"PEXPIRE", "mykey"}
		_, err := server.handleCommand(context.Background(), cmd, newTestState())
		assert.Error(t, err)
		assert.Equal(t, "ERR wrong number of arguments for 'PEXPIRE' command", err.Error())
	})

	// Test case 3: PEXPIRE with invalid milliseconds
	t.Run("PEXPIRE with invalid milliseconds", func(t *testing.T) {
		cmd := []string{"PEXPIRE", "mykey", "not-a-number"}
		_, err := server.handleCommand(context.Background(), cmd, newTestState())
		assert.Error(t, err)
		assert.Equal(t, "ERR value is not an integer or out of range", err.Error())
	})
}

func TestHIncrByFloatCommand(t *testing.T) {
	db, mock := redismock.NewClientMock()

	server := &Server{
		client: db,
	}

	// Test case 1: Successful HINCRBYFLOAT
	t.Run("Successful HINCRBYFLOAT", func(t *testing.T) {
		cmd := []string{"HINCRBYFLOAT", "myhash", "field1", "2.5"}
		mock.ExpectHIncrByFloat("myhash", "field1", 2.5).SetVal(5.5)

		response, err := server.handleCommand(context.Background(), cmd, newTestState())
		assert.NoError(t, err)
		assert.Equal(t, ":5.5\r\n", string(response))
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	// Test case 2: HINCRBYFLOAT with negative value
	t.Run("HINCRBYFLOAT with negative value", func(t *testing.T) {
		cmd := []string{"HINCRBYFLOAT", "myhash", "field1", "-1.5"}
		mock.ExpectHIncrByFloat("myhash", "field1", -1.5).SetVal(1.0)

		response, err := server.handleCommand(context.Background(), cmd, newTestState())
		assert.NoError(t, err)
		assert.Equal(t, ":1\r\n", string(response))
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	// Test case 3: HINCRBYFLOAT with wrong number of arguments
	t.Run("HINCRBYFLOAT with wrong number of arguments", func(t *testing.T) {
		cmd := []string{"HINCRBYFLOAT", "myhash", "field1"}
		_, err := server.handleCommand(context.Background(), cmd, newTestState())
		assert.Error(t, err)
		assert.Equal(t, "ERR wrong number of arguments for 'HINCRBYFLOAT' command", err.Error())
	})

	// Test case 4: HINCRBYFLOAT with invalid float
	t.Run("HINCRBYFLOAT with invalid float", func(t *testing.T) {
		cmd := []string{"HINCRBYFLOAT", "myhash", "field1", "not-a-float"}
		_, err := server.handleCommand(context.Background(), cmd, newTestState())
		assert.Error(t, err)
		assert.Equal(t, "ERR value is not a valid float", err.Error())
	})
}

func TestHGetAllCommand(t *testing.T) {
	db, mock := redismock.NewClientMock()

	server := &Server{
		client: db,
	}

	// Test case 1: Successful HGETALL
	t.Run("Successful HGETALL", func(t *testing.T) {
		cmd := []string{"HGETALL", "myhash"}
		mock.ExpectHGetAll("myhash").SetVal(map[string]string{"field1": "value1"})

		response, err := server.handleCommand(context.Background(), cmd, newTestState())
		assert.NoError(t, err)
		assert.Equal(t, "*2\r\n$6\r\nfield1\r\n$6\r\nvalue1\r\n", string(response))
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	// Test case 2: HGETALL with nonexistent key
	t.Run("HGETALL with nonexistent key", func(t *testing.T) {
		cmd := []string{"HGETALL", "nonexistent"}
		mock.ExpectHGetAll("nonexistent").SetVal(map[string]string{})

		response, err := server.handleCommand(context.Background(), cmd, newTestState())
		assert.NoError(t, err)
		assert.Equal(t, "*0\r\n", string(response))
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	// Test case 3: HGETALL with wrong number of arguments
	t.Run("HGETALL with wrong number of arguments", func(t *testing.T) {
		cmd := []string{"HGETALL"}
		_, err := server.handleCommand(context.Background(), cmd, newTestState())
		assert.Error(t, err)
		assert.Equal(t, "ERR wrong number of arguments for 'HGETALL' command", err.Error())
	})
}

func TestHKeysCommand(t *testing.T) {
	db, mock := redismock.NewClientMock()

	server := &Server{
		client: db,
	}

	// Test case 1: Successful HKEYS
	t.Run("Successful HKEYS", func(t *testing.T) {
		cmd := []string{"HKEYS", "myhash"}
		mock.ExpectHKeys("myhash").SetVal([]string{"field1", "field2"})

		response, err := server.handleCommand(context.Background(), cmd, newTestState())
		assert.NoError(t, err)
		assert.Equal(t, "*2\r\n$6\r\nfield1\r\n$6\r\nfield2\r\n", string(response))
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	// Test case 2: HKEYS with nonexistent key
	t.Run("HKEYS with nonexistent key", func(t *testing.T) {
		cmd := []string{"HKEYS", "nonexistent"}
		mock.ExpectHKeys("nonexistent").SetVal([]string{})

		response, err := server.handleCommand(context.Background(), cmd, newTestState())
		assert.NoError(t, err)
		assert.Equal(t, "*0\r\n", string(response))
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	// Test case 3: HKEYS with wrong number of arguments
	t.Run("HKEYS with wrong number of arguments", func(t *testing.T) {
		cmd := []string{"HKEYS"}
		_, err := server.handleCommand(context.Background(), cmd, newTestState())
		assert.Error(t, err)
		assert.Equal(t, "ERR wrong number of arguments for 'HKEYS' command", err.Error())
	})
}

func TestHValsCommand(t *testing.T) {
	db, mock := redismock.NewClientMock()

	server := &Server{
		client: db,
	}

	// Test case 1: Successful HVALS
	t.Run("Successful HVALS", func(t *testing.T) {
		cmd := []string{"HVALS", "myhash"}
		mock.ExpectHVals("myhash").SetVal([]string{"value1", "value2"})

		response, err := server.handleCommand(context.Background(), cmd, newTestState())
		assert.NoError(t, err)
		assert.Equal(t, "*2\r\n$6\r\nvalue1\r\n$6\r\nvalue2\r\n", string(response))
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	// Test case 2: HVALS with nonexistent key
	t.Run("HVALS with nonexistent key", func(t *testing.T) {
		cmd := []string{"HVALS", "nonexistent"}
		mock.ExpectHVals("nonexistent").SetVal([]string{})

		response, err := server.handleCommand(context.Background(), cmd, newTestState())
		assert.NoError(t, err)
		assert.Equal(t, "*0\r\n", string(response))
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	// Test case 3: HVALS with wrong number of arguments
	t.Run("HVALS with wrong number of arguments", func(t *testing.T) {
		cmd := []string{"HVALS"}
		_, err := server.handleCommand(context.Background(), cmd, newTestState())
		assert.Error(t, err)
		assert.Equal(t, "ERR wrong number of arguments for 'HVALS' command", err.Error())
	})
}

func TestTransactionCommands(t *testing.T) {
	db, mock := redismock.NewClientMock()

	server := &Server{
		client: db,
	}

	// Test case 1: MULTI command
	t.Run("MULTI command", func(t *testing.T) {
		state := newTestState()
		cmd := []string{"MULTI"}
		response, err := server.handleCommand(context.Background(), cmd, state)
		assert.NoError(t, err)
		assert.Equal(t, "+OK\r\n", string(response))
		assert.True(t, state.inTransaction)
	})

	// Test case 2: Commands are queued during transaction
	t.Run("Commands queued in transaction", func(t *testing.T) {
		state := newTestState()

		// Start transaction
		multiCmd := []string{"MULTI"}
		response, err := server.handleCommand(context.Background(), multiCmd, state)
		assert.NoError(t, err)
		assert.Equal(t, "+OK\r\n", string(response))

		// Queue SET command
		setCmd := []string{"SET", "key1", "value1"}
		response, err = server.handleCommand(context.Background(), setCmd, state)
		assert.NoError(t, err)
		assert.Equal(t, "+QUEUED\r\n", string(response))

		// Queue GET command
		getCmd := []string{"GET", "key1"}
		response, err = server.handleCommand(context.Background(), getCmd, state)
		assert.NoError(t, err)
		assert.Equal(t, "+QUEUED\r\n", string(response))

		// Verify commands were queued
		assert.Equal(t, 2, len(state.queuedCmds))
		assert.Equal(t, []string{"SET", "key1", "value1"}, state.queuedCmds[0])
		assert.Equal(t, []string{"GET", "key1"}, state.queuedCmds[1])
	})

	// Test case 3: EXEC executes queued commands
	t.Run("EXEC executes queued commands", func(t *testing.T) {
		state := newTestState()
		state.inTransaction = true
		state.queuedCmds = [][]string{
			{"SET", "key1", "value1"},
			{"GET", "key1"},
		}

		// Mock pipeline execution
		mock.ExpectTxPipeline()
		mock.ExpectDo("SET", "key1", "value1").SetVal("OK")
		mock.ExpectDo("GET", "key1").SetVal("value1")
		mock.ExpectTxPipelineExec()

		execCmd := []string{"EXEC"}
		_, err := server.handleCommand(context.Background(), execCmd, state)
		assert.NoError(t, err)

		// Transaction should be ended
		assert.False(t, state.inTransaction)
		assert.Equal(t, 0, len(state.queuedCmds))
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	// Test case 4: EXEC without MULTI
	t.Run("EXEC without MULTI", func(t *testing.T) {
		state := newTestState()
		execCmd := []string{"EXEC"}
		_, err := server.handleCommand(context.Background(), execCmd, state)
		assert.Error(t, err)
		assert.Equal(t, "ERR EXEC without MULTI", err.Error())
	})

	// Test case 5: DISCARD cancels transaction
	t.Run("DISCARD cancels transaction", func(t *testing.T) {
		state := newTestState()
		state.inTransaction = true
		state.queuedCmds = [][]string{
			{"SET", "key1", "value1"},
		}

		discardCmd := []string{"DISCARD"}
		response, err := server.handleCommand(context.Background(), discardCmd, state)
		assert.NoError(t, err)
		assert.Equal(t, "+OK\r\n", string(response))
		assert.False(t, state.inTransaction)
		assert.Equal(t, 0, len(state.queuedCmds))
	})

	// Test case 6: DISCARD without MULTI
	t.Run("DISCARD without MULTI", func(t *testing.T) {
		state := newTestState()
		discardCmd := []string{"DISCARD"}
		_, err := server.handleCommand(context.Background(), discardCmd, state)
		assert.Error(t, err)
		assert.Equal(t, "ERR DISCARD without MULTI", err.Error())
	})

	// Test case 7: Nested MULTI not allowed
	t.Run("Nested MULTI not allowed", func(t *testing.T) {
		state := newTestState()
		state.inTransaction = true

		multiCmd := []string{"MULTI"}
		_, err := server.handleCommand(context.Background(), multiCmd, state)
		assert.Error(t, err)
		assert.Equal(t, "ERR MULTI calls can not be nested", err.Error())
	})

	// Test case 8: WATCH command
	t.Run("WATCH command", func(t *testing.T) {
		state := newTestState()

		watchCmd := []string{"WATCH", "key1", "key2"}
		response, err := server.handleCommand(context.Background(), watchCmd, state)
		assert.NoError(t, err)
		assert.Equal(t, "+OK\r\n", string(response))
		assert.Equal(t, []string{"key1", "key2"}, state.watchedKeys)
	})

	// Test case 9: WATCH inside MULTI not allowed
	t.Run("WATCH inside MULTI not allowed", func(t *testing.T) {
		state := newTestState()
		state.inTransaction = true

		watchCmd := []string{"WATCH", "key1"}
		_, err := server.handleCommand(context.Background(), watchCmd, state)
		assert.Error(t, err)
		assert.Equal(t, "ERR WATCH inside MULTI is not allowed", err.Error())
	})

	// Test case 10: UNWATCH command
	t.Run("UNWATCH command", func(t *testing.T) {
		state := newTestState()
		state.watchedKeys = []string{"key1", "key2"}

		unwatchCmd := []string{"UNWATCH"}
		response, err := server.handleCommand(context.Background(), unwatchCmd, state)
		assert.NoError(t, err)
		assert.Equal(t, "+OK\r\n", string(response))
		assert.Equal(t, 0, len(state.watchedKeys))
	})

	// Test case 11: WATCH with wrong number of arguments
	t.Run("WATCH with wrong number of arguments", func(t *testing.T) {
		state := newTestState()

		watchCmd := []string{"WATCH"}
		_, err := server.handleCommand(context.Background(), watchCmd, state)
		assert.Error(t, err)
		assert.Equal(t, "ERR wrong number of arguments for 'watch' command", err.Error())
	})
}





