# Redis Proxy API Documentation

This document details all the commands supported by Redis Proxy and their usage.

## Table of Contents

- [Connection Commands](#connection-commands)
- [Key Operation Commands](#key-operation-commands)
- [String Commands](#string-commands)
- [Hash Commands](#hash-commands)
- [List Commands](#list-commands)
- [Set Commands](#set-commands)
- [Sorted Set Commands](#sorted-set-commands)
- [Server Commands](#server-commands)
- [Cluster Commands](#cluster-commands)

---

## Connection Commands

### PING

Tests if the connection to the server is still alive.

**Syntax:**
```
PING
```

**Return Value:**
- String: `PONG`

**Example:**
```bash
127.0.0.1:16379> PING
PONG
```

---


### AUTH

Authenticates to the server.

**Syntax:**
```
AUTH password
```

**Parameters:**
- `password`: The password

**Return Value:**
- String: `OK`

**Note:** This command always returns OK; the actual authentication is handled by the backend Redis.

**Example:**
```bash
127.0.0.1:16379> AUTH mypassword
OK
```

---


### QUIT

Closes the connection.

**Syntax:**
```
QUIT
```

**Return Value:**
- String: `OK`

**Example:**
```bash
127.0.0.1:16379> QUIT
OK
```

---


### SELECT

Changes the selected database for the current connection.

**Syntax:**
```
SELECT db
```

**Parameters:**
- `db`: The database index (0-15)

**Return Value:**
- String: `OK`

**Errors:**
- `ERR invalid DB index` - Invalid database index
- `ERR DB index is out of range` - Database index is out of range

**Note:** Cluster mode does not support multiple databases.

**Example:**
```bash
127.0.0.1:16379> SELECT 1
OK
```

---

## Key Operation Commands

### DEL

Removes the specified keys.

**Syntax:**
```
DEL key [key ...]
```

**Parameters:**
- `key`: The key(s) to delete

**Return Value:**
- Integer: The number of keys that were removed

**Example:**
```bash
127.0.0.1:16379> SET key1 "value1"
OK
127.0.0.1:16379> SET key2 "value2"
OK
127.0.0.1:16379> DEL key1 key2
(integer) 2
```

---


### EXISTS

Checks if one or more keys exist.

**Syntax:**
```
EXISTS key [key ...]
```

**Parameters:**
- `key`: The key(s) to check

**Return Value:**
- Integer: The number of keys that exist

**Example:**
```bash
127.0.0.1:16379> SET mykey "Hello"
OK
127.0.0.1:16379> EXISTS mykey
(integer) 1
127.0.0.1:16379> EXISTS nosuchkey
(integer) 0
```

---


### EXPIRE

Sets a key's time to live in seconds.

**Syntax:**
```
EXPIRE key seconds
```

**Parameters:**
- `key`: The key name
- `seconds`: The expiration time in seconds

**Return Value:**
- Integer: 1 if the timeout was set, 0 if the key does not exist

**Example:**
```bash
127.0.0.1:16379> SET mykey "Hello"
OK
127.0.0.1:16379> EXPIRE mykey 10
(integer) 1
```

---


### SCAN

Iterates the keys in the database.

**Syntax:**
```
SCAN cursor [MATCH pattern] [COUNT count]
```

**Parameters:**
- `cursor`: The cursor
- `MATCH pattern`: Optional, the matching pattern
- `COUNT count`: Optional, the number of elements to return per iteration

**Return Value:**
- Array: [next cursor, [list of keys]]

**Example:**
```bash
127.0.0.1:16379> SCAN 0
1) "0"
2) 1)"key1"
   2)"key2"
   3)"key3"

127.0.0.1:16379> SCAN 0 MATCH user:* COUNT 100
1) "0"
2) 1)"user:1"
   2)"user:2"
```

---

## String Commands

### GET

Gets the value of a key.

**Syntax:**
```
GET key
```

**Parameters:**
- `key`: The key name

**Return Value:**
- String: The value of the key
- nil: If the key does not exist

**Example:**
```bash
127.0.0.1:16379> GET mykey
"Hello"
127.0.0.1:16379> GET nonexisting
(nil)
```

---


### SET

Sets the value of a key.

**Syntax:**
```
SET key value
```

**Parameters:**
- `key`: The key name
- `value`: The value

**Return Value:**
- String: `OK`

**Example:**
```bash
127.0.0.1:16379> SET mykey "Hello"
OK
127.0.0.1:16379> GET mykey
"Hello"
```

---


### SETEX

Sets the value and expiration of a key.

**Syntax:**
```
SETEX key seconds value
```

**Parameters:**
- `key`: The key name
- `seconds`: The expiration time in seconds
- `value`: The value

**Return Value:**
- String: `OK`

**Errors:**
- `ERR value is not an integer or out of range` - Invalid `seconds` parameter

**Example:**
```bash
127.0.0.1:16379> SETEX mykey 10 "Hello"
OK
127.0.0.1:16379> TTL mykey
(integer) 10
127.0.0.1:16379> GET mykey
"Hello"
```

---


### INCR

Increments the integer value of a key by one.

**Syntax:**
```
INCR key
```

**Parameters:**
- `key`: The key name

**Return Value:**
- Integer: The value of the key after the increment

**Example:**
```bash
127.0.0.1:16379> SET counter 10
OK
127.0.0.1:16379> INCR counter
(integer) 11
127.0.0.1:16379> INCR counter
(integer) 12
```

---


### DECR

Decrements the integer value of a key by one.

**Syntax:**
```
DECR key
```

**Parameters:**
- `key`: The key name

**Return Value:**
- Integer: The value of the key after the decrement

**Example:**
```bash
127.0.0.1:16379> SET counter 10
OK
127.0.0.1:16379> DECR counter
(integer) 9
127.0.0.1:16379> DECR counter
(integer) 8
```

---

## Hash Commands

### HGET

Gets the value of a hash field.

**Syntax:**
```
HGET key field
```

**Parameters:**
- `key`: The hash key name
- `field`: The field name

**Return Value:**
- String: The value of the field
- nil: If the field does not exist

**Example:**
```bash
127.0.0.1:16379> HSET myhash field1 "foo"
(integer) 1
127.0.0.1:16379> HGET myhash field1
"foo"
127.0.0.1:16379> HGET myhash field2
(nil)
```

---


### HSET

Sets the string value of a hash field.

**Syntax:**
```
HSET key field value
```

**Parameters:**
- `key`: The hash key name
- `field`: The field name
- `value`: The value

**Return Value:**
- Integer: 1 if the field is a new field, 0 if the field was updated

**Example:**
```bash
127.0.0.1:16379> HSET myhash field1 "Hello"
(integer) 1
127.0.0.1:16379> HGET myhash field1
"Hello"
```

---


### HDEL

Deletes one or more hash fields.

**Syntax:**
```
HDEL key field [field ...]
```

**Parameters:**
- `key`: The hash key name
- `field`: The field(s) to delete

**Return Value:**
- Integer: The number of fields that were removed

**Example:**
```bash
127.0.0.1:16379> HSET myhash field1 "foo"
(integer) 1
127.0.0.1:16379> HDEL myhash field1
(integer) 1
127.0.0.1:16379> HDEL myhash field2
(integer) 0
```

---

## List Commands

### LPUSH

Prepends one or multiple values to a list.

**Syntax:**
```
LPUSH key value [value ...]
```

**Parameters:**
- `key`: The list key name
- `value`: The value(s)

**Return Value:**
- Integer: The length of the list after the push operation

**Example:**
```bash
127.0.0.1:16379> LPUSH mylist "world"
(integer) 1
127.0.0.1:16379> LPUSH mylist "hello"
(integer) 2
```

---


### RPUSH

Appends one or multiple values to a list.

**Syntax:**
```
RPUSH key value [value ...]
```

**Parameters:**
- `key`: The list key name
- `value`: The value(s)

**Return Value:**
- Integer: The length of the list after the push operation

**Example:**
```bash
127.0.0.1:16379> RPUSH mylist "hello"
(integer) 1
127.0.0.1:16379> RPUSH mylist "world"
(integer) 2
```

---


### LPOP

Removes and returns the first element of a list.

**Syntax:**
```
LPOP key
```

**Parameters:**
- `key`: The list key name

**Return Value:**
- String: The value of the first element
- nil: If the list does not exist or is empty

**Example:**
```bash
127.0.0.1:16379> RPUSH mylist "one"
(integer) 1
127.0.0.1:16379> RPUSH mylist "two"
(integer) 2
127.0.0.1:16379> LPOP mylist
"one"
```

---


### RPOP

Removes and returns the last element of a list.

**Syntax:**
```
RPOP key
```

**Parameters:**
- `key`: The list key name

**Return Value:**
- String: The value of the last element
- nil: If the list does not exist or is empty

**Example:**
```bash
127.0.0.1:16379> RPUSH mylist "one"
(integer) 1
127.0.0.1:16379> RPUSH mylist "two"
(integer) 2
127.0.0.1:16379> RPOP mylist
"two"
```

---

## Set Commands

### SADD

Adds one or more members to a set.

**Syntax:**
```
SADD key member [member ...]
```

**Parameters:**
- `key`: The set key name
- `member`: The member(s)

**Return Value:**
- Integer: The number of members that were added to the set

**Example:**
```bash
127.0.0.1:16379> SADD myset "Hello"
(integer) 1
127.0.0.1:16379> SADD myset "World"
(integer) 1
127.0.0.1:16379> SADD myset "Hello"
(integer) 0
```

---


### SREM

Removes one or more members from a set.

**Syntax:**
```
SREM key member [member ...]
```

**Parameters:**
- `key`: The set key name
- `member`: The member(s)

**Return Value:**
- Integer: The number of members that were removed from the set

**Example:**
```bash
127.0.0.1:16379> SADD myset "one"
(integer) 1
127.0.0.1:16379> SADD myset "two"
(integer) 1
127.0.0.1:16379> SREM myset "one"
(integer) 1
```

---


### SMEMBERS

Gets all the members in a set.

**Syntax:**
```
SMEMBERS key
```

**Parameters:**
- `key`: The set key name

**Return Value:**
- Array: All members of the set

**Example:**
```bash
127.0.0.1:16379> SADD myset "Hello"
(integer) 1
127.0.0.1:16379> SADD myset "World"
(integer) 1
127.0.0.1:16379> SMEMBERS myset
1)"Hello"
2)"World"
```

---

## Sorted Set Commands

### ZADD

Adds a member to a sorted set, or updates its score if it already exists.

**Syntax:**
```
ZADD key score member
```

**Parameters:**
- `key`: The sorted set key name
- `score`: The score
- `member`: The member

**Return Value:**
- Integer: The number of new members added to the sorted set

**Errors:**
- `ERR value is not a valid float` - Invalid `score` parameter

**Example:**
```bash
127.0.0.1:16379> ZADD myzset 1 "one"
(integer) 1
127.0.0.1:16379> ZADD myzset 2 "two"
(integer) 1
127.0.0.1:16379> ZADD myzset 3 "three"
(integer) 1
```

---


### ZREM

Removes one or more members from a sorted set.

**Syntax:**
```
ZREM key member [member ...]
```

**Parameters:**
- `key`: The sorted set key name
- `member`: The member(s)

**Return Value:**
- Integer: The number of members removed from the sorted set

**Example:**
```bash
127.0.0.1:16379> ZADD myzset 1 "one"
(integer) 1
127.0.0.1:16379> ZADD myzset 2 "two"
(integer) 1
127.0.0.1:16379> ZREM myzset "two"
(integer) 1
```

---


### ZRANGE

Returns a range of members in a sorted set, by index.

**Syntax:**
```
ZRANGE key start stop
```

**Parameters:**
- `key`: The sorted set key name
- `start`: The start index
- `stop`: The stop index

**Return Value:**
- Array: A list of members in the specified range

**Errors:**
- `ERR value is not an integer or out of range` - Invalid `start` or `stop` parameter

**Example:**
```bash
127.0.0.1:16379> ZADD myzset 1 "one"
(integer) 1
127.0.0.1:16379> ZADD myzset 2 "two"
(integer) 1
127.0.0.1:16379> ZADD myzset 3 "three"
(integer) 1
127.0.0.1:16379> ZRANGE myzset 0 -1
1)"one"
2)"two"
3)"three"
```

---

## Server Commands

### INFO

Returns information and statistics about the server.

**Syntax:**
```
INFO
```

**Return Value:**
- String: Server information

**Example:**
```bash
127.0.0.1:16379> INFO
# Server
redis_version:6.0.0
redis_mode:standalone
tcp_port:6739
# Clients
connected_clients:1
# Memory
used_memory_human:1.00M
```

---


### CONFIG

Configures server parameters.

**Syntax:**
```
CONFIG GET parameter
CONFIG SET parameter value
```

**Parameters:**
- `parameter`: The configuration parameter name
- `value`: The configuration value

**Return Value:**
- CONFIG GET: Array (currently returns an empty array)
- CONFIG SET: String `OK`

**Example:**
```bash
127.0.0.1:16379> CONFIG GET maxmemory
(empty array)
127.0.0.1:16379> CONFIG SET maxmemory 1000000
OK
```

---


### DBSIZE

Returns the number of keys in the selected database.

**Syntax:**
```
DBSIZE
```

**Return Value:**
- Integer: The number of keys

**Example:**
```bash
127.0.0.1:16379> DBSIZE
(integer) 5
```

---

## Cluster Commands

### CLUSTER

Returns information about the cluster.

**Syntax:**
```
CLUSTER
```

**Return Value:**
- String: Cluster information

**Example:**
```bash
127.0.0.1:16379> CLUSTER
cluster_state:ok
cluster_slots_assigned:16384
...
```

---


### MODULE

Module management commands.

**Syntax:**
```
MODULE LIST
MODULE LOAD path
```

**Return Value:**
- MODULE LIST: Array (currently returns an empty array)
- MODULE LOAD: String `OK`

**Example:**
```bash
127.0.0.1:16379> MODULE LIST
(empty array)
127.0.0.1:16379> MODULE LOAD /path/to/module.so
OK
```

---

## Error Responses

All commands return an error message on failure, in the format:

```
-ERR error message
```

Common errors:
- `ERR wrong number of arguments for 'command' command` - Incorrect number of arguments
- `ERR unknown command 'command'` - Unknown command
- `ERR value is not an integer or out of range` - Value is not an integer or is out of range
- `ERR value is not a valid float` - Value is not a valid float
- `ERR invalid DB index` - Invalid database index

---

## RESP Protocol

Redis Proxy uses the RESP (REdis Serialization Protocol) to communicate with clients.

### Data Types

1. **Simple Strings**: `+OK\r\n`
2. **Errors**: `-ERR unknown command\r\n`
3. **Integers**: `:1000\r\n`
4. **Bulk Strings**: `$6\r\nfoobar\r\n`
5. **Arrays**: `*2\r\n$3\r\nfoo\r\n$3\r\nbar\r\n`

### Null Value Representation

- Null Bulk String: `$-1\r\n`
- Null Array: `*-1\r\n`

---

## Performance Considerations

1. **Connection Reuse**: It is recommended to use a connection pool
2. **Batch Operations**: Use commands that support multiple arguments (e.g., DEL, SADD)
3. **Cluster Mode**: Be mindful of key distribution to avoid hotspots
4. **Timeout Settings**: Set reasonable client timeout values

---

## Limitations

1. Cluster mode does not support multiple databases
2. Transactions (MULTI/EXEC) are not supported
3. Publish/Subscribe (PUB/SUB) is not supported
4. Lua scripts (EVAL/EVALSHA) are not supported
5. Some advanced commands are not implemented

---

## More Information

For more information, please refer to:
- [Redis Official Documentation](https://redis.io/commands)
- [RESP Protocol Specification](https://redis.io/topics/protocol)
