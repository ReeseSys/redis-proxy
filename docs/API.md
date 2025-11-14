# Redis Proxy API 文档

本文档详细说明了 Redis Proxy 支持的所有命令及其使用方法。

## 目录

- [连接命令](#连接命令)
- [键操作命令](#键操作命令)
- [字符串命令](#字符串命令)
- [哈希表命令](#哈希表命令)
- [列表命令](#列表命令)
- [集合命令](#集合命令)
- [有序集合命令](#有序集合命令)
- [服务器命令](#服务器命令)
- [集群命令](#集群命令)

---

## 连接命令

### PING

测试与服务器的连接是否正常。

**语法:**
```
PING
```

**返回值:**
- 字符串: `PONG`

**示例:**
```bash
127.0.0.1:16379> PING
PONG
```

---

### AUTH

进行身份验证。

**语法:**
```
AUTH password
```

**参数:**
- `password`: 密码

**返回值:**
- 字符串: `OK`

**注意:** 此命令总是返回 OK,实际认证由后端 Redis 处理。

**示例:**
```bash
127.0.0.1:16379> AUTH mypassword
OK
```

---

### QUIT

关闭连接。

**语法:**
```
QUIT
```

**返回值:**
- 字符串: `OK`

**示例:**
```bash
127.0.0.1:16379> QUIT
OK
```

---

### SELECT

切换到指定的数据库。

**语法:**
```
SELECT db
```

**参数:**
- `db`: 数据库索引 (0-15)

**返回值:**
- 字符串: `OK`

**错误:**
- `ERR invalid DB index` - 数据库索引无效
- `ERR DB index is out of range` - 数据库索引超出范围

**注意:** 集群模式不支持多数据库。

**示例:**
```bash
127.0.0.1:16379> SELECT 1
OK
```

---

## 键操作命令

### DEL

删除一个或多个键。

**语法:**
```
DEL key [key ...]
```

**参数:**
- `key`: 要删除的键

**返回值:**
- 整数: 被删除键的数量

**示例:**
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

检查一个或多个键是否存在。

**语法:**
```
EXISTS key [key ...]
```

**参数:**
- `key`: 要检查的键

**返回值:**
- 整数: 存在的键的数量

**示例:**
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

为键设置过期时间(秒)。

**语法:**
```
EXPIRE key seconds
```

**参数:**
- `key`: 键名
- `seconds`: 过期时间(秒)

**返回值:**
- 整数: 1 如果设置成功,0 如果键不存在

**示例:**
```bash
127.0.0.1:16379> SET mykey "Hello"
OK
127.0.0.1:16379> EXPIRE mykey 10
(integer) 1
```

---

### SCAN

迭代数据库中的键。

**语法:**
```
SCAN cursor [MATCH pattern] [COUNT count]
```

**参数:**
- `cursor`: 游标
- `MATCH pattern`: 可选,匹配模式
- `COUNT count`: 可选,每次迭代返回的元素数量

**返回值:**
- 数组: [下一个游标, [键列表]]

**示例:**
```bash
127.0.0.1:16379> SCAN 0
1) "0"
2) 1) "key1"
   2) "key2"
   3) "key3"

127.0.0.1:16379> SCAN 0 MATCH user:* COUNT 100
1) "0"
2) 1) "user:1"
   2) "user:2"
```

---

## 字符串命令

### GET

获取键的值。

**语法:**
```
GET key
```

**参数:**
- `key`: 键名

**返回值:**
- 字符串: 键的值
- nil: 键不存在

**示例:**
```bash
127.0.0.1:16379> GET mykey
"Hello"
127.0.0.1:16379> GET nonexisting
(nil)
```

---

### SET

设置键的值。

**语法:**
```
SET key value
```

**参数:**
- `key`: 键名
- `value`: 值

**返回值:**
- 字符串: `OK`

**示例:**
```bash
127.0.0.1:16379> SET mykey "Hello"
OK
127.0.0.1:16379> GET mykey
"Hello"
```

---

### SETEX

设置键的值并指定过期时间(秒)。

**语法:**
```
SETEX key seconds value
```

**参数:**
- `key`: 键名
- `seconds`: 过期时间(秒)
- `value`: 值

**返回值:**
- 字符串: `OK`

**错误:**
- `ERR value is not an integer or out of range` - seconds 参数无效

**示例:**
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

将键的值加 1。

**语法:**
```
INCR key
```

**参数:**
- `key`: 键名

**返回值:**
- 整数: 增加后的值

**示例:**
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

将键的值减 1。

**语法:**
```
DECR key
```

**参数:**
- `key`: 键名

**返回值:**
- 整数: 减少后的值

**示例:**
```bash
127.0.0.1:16379> SET counter 10
OK
127.0.0.1:16379> DECR counter
(integer) 9
127.0.0.1:16379> DECR counter
(integer) 8
```

---

## 哈希表命令

### HGET

获取哈希表中指定字段的值。

**语法:**
```
HGET key field
```

**参数:**
- `key`: 哈希表键名
- `field`: 字段名

**返回值:**
- 字符串: 字段的值
- nil: 字段不存在

**示例:**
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

设置哈希表中字段的值。

**语法:**
```
HSET key field value
```

**参数:**
- `key`: 哈希表键名
- `field`: 字段名
- `value`: 值

**返回值:**
- 整数: 1 如果是新字段,0 如果是更新已存在的字段

**示例:**
```bash
127.0.0.1:16379> HSET myhash field1 "Hello"
(integer) 1
127.0.0.1:16379> HGET myhash field1
"Hello"
```

---

### HDEL

删除哈希表中的一个或多个字段。

**语法:**
```
HDEL key field [field ...]
```

**参数:**
- `key`: 哈希表键名
- `field`: 字段名

**返回值:**
- 整数: 被删除字段的数量

**示例:**
```bash
127.0.0.1:16379> HSET myhash field1 "foo"
(integer) 1
127.0.0.1:16379> HDEL myhash field1
(integer) 1
127.0.0.1:16379> HDEL myhash field2
(integer) 0
```

---

## 列表命令

### LPUSH

将一个或多个值插入到列表头部。

**语法:**
```
LPUSH key value [value ...]
```

**参数:**
- `key`: 列表键名
- `value`: 值

**返回值:**
- 整数: 列表的长度

**示例:**
```bash
127.0.0.1:16379> LPUSH mylist "world"
(integer) 1
127.0.0.1:16379> LPUSH mylist "hello"
(integer) 2
```

---

### RPUSH

将一个或多个值插入到列表尾部。

**语法:**
```
RPUSH key value [value ...]
```

**参数:**
- `key`: 列表键名
- `value`: 值

**返回值:**
- 整数: 列表的长度

**示例:**
```bash
127.0.0.1:16379> RPUSH mylist "hello"
(integer) 1
127.0.0.1:16379> RPUSH mylist "world"
(integer) 2
```

---

### LPOP

移除并返回列表的第一个元素。

**语法:**
```
LPOP key
```

**参数:**
- `key`: 列表键名

**返回值:**
- 字符串: 第一个元素的值
- nil: 列表不存在或为空

**示例:**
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

移除并返回列表的最后一个元素。

**语法:**
```
RPOP key
```

**参数:**
- `key`: 列表键名

**返回值:**
- 字符串: 最后一个元素的值
- nil: 列表不存在或为空

**示例:**
```bash
127.0.0.1:16379> RPUSH mylist "one"
(integer) 1
127.0.0.1:16379> RPUSH mylist "two"
(integer) 2
127.0.0.1:16379> RPOP mylist
"two"
```

---

## 集合命令

### SADD

向集合添加一个或多个成员。

**语法:**
```
SADD key member [member ...]
```

**参数:**
- `key`: 集合键名
- `member`: 成员

**返回值:**
- 整数: 被添加到集合中的新成员数量

**示例:**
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

移除集合中的一个或多个成员。

**语法:**
```
SREM key member [member ...]
```

**参数:**
- `key`: 集合键名
- `member`: 成员

**返回值:**
- 整数: 被移除的成员数量

**示例:**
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

返回集合中的所有成员。

**语法:**
```
SMEMBERS key
```

**参数:**
- `key`: 集合键名

**返回值:**
- 数组: 集合中的所有成员

**示例:**
```bash
127.0.0.1:16379> SADD myset "Hello"
(integer) 1
127.0.0.1:16379> SADD myset "World"
(integer) 1
127.0.0.1:16379> SMEMBERS myset
1) "Hello"
2) "World"
```

---

## 有序集合命令

### ZADD

向有序集合添加一个成员,或更新已存在成员的分数。

**语法:**
```
ZADD key score member
```

**参数:**
- `key`: 有序集合键名
- `score`: 分数
- `member`: 成员

**返回值:**
- 整数: 被添加的新成员数量

**错误:**
- `ERR value is not a valid float` - score 参数无效

**示例:**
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

移除有序集合中的一个或多个成员。

**语法:**
```
ZREM key member [member ...]
```

**参数:**
- `key`: 有序集合键名
- `member`: 成员

**返回值:**
- 整数: 被移除的成员数量

**示例:**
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

返回有序集合中指定区间内的成员。

**语法:**
```
ZRANGE key start stop
```

**参数:**
- `key`: 有序集合键名
- `start`: 开始索引
- `stop`: 结束索引

**返回值:**
- 数组: 指定区间内的成员列表

**错误:**
- `ERR value is not an integer or out of range` - start 或 stop 参数无效

**示例:**
```bash
127.0.0.1:16379> ZADD myzset 1 "one"
(integer) 1
127.0.0.1:16379> ZADD myzset 2 "two"
(integer) 1
127.0.0.1:16379> ZADD myzset 3 "three"
(integer) 1
127.0.0.1:16379> ZRANGE myzset 0 -1
1) "one"
2) "two"
3) "three"
```

---

## 服务器命令

### INFO

返回关于服务器的信息和统计数据。

**语法:**
```
INFO
```

**返回值:**
- 字符串: 服务器信息

**示例:**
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

配置服务器参数。

**语法:**
```
CONFIG GET parameter
CONFIG SET parameter value
```

**参数:**
- `parameter`: 配置参数名
- `value`: 配置值

**返回值:**
- CONFIG GET: 数组 (当前实现返回空数组)
- CONFIG SET: 字符串 `OK`

**示例:**
```bash
127.0.0.1:16379> CONFIG GET maxmemory
(empty array)
127.0.0.1:16379> CONFIG SET maxmemory 1000000
OK
```

---

### DBSIZE

返回当前数据库的键数量。

**语法:**
```
DBSIZE
```

**返回值:**
- 整数: 键的数量

**示例:**
```bash
127.0.0.1:16379> DBSIZE
(integer) 5
```

---

## 集群命令

### CLUSTER

返回集群信息。

**语法:**
```
CLUSTER
```

**返回值:**
- 字符串: 集群信息

**示例:**
```bash
127.0.0.1:16379> CLUSTER
cluster_state:ok
cluster_slots_assigned:16384
...
```

---

### MODULE

模块管理命令。

**语法:**
```
MODULE LIST
MODULE LOAD path
```

**返回值:**
- MODULE LIST: 数组 (当前实现返回空数组)
- MODULE LOAD: 字符串 `OK`

**示例:**
```bash
127.0.0.1:16379> MODULE LIST
(empty array)
127.0.0.1:16379> MODULE LOAD /path/to/module.so
OK
```

---

## 错误响应

所有命令在出错时都会返回错误信息,格式为:

```
-ERR error message
```

常见错误:
- `ERR wrong number of arguments for 'command' command` - 参数数量错误
- `ERR unknown command 'command'` - 未知命令
- `ERR value is not an integer or out of range` - 值不是整数或超出范围
- `ERR value is not a valid float` - 值不是有效的浮点数
- `ERR invalid DB index` - 无效的数据库索引

---

## RESP 协议

Redis Proxy 使用 RESP (REdis Serialization Protocol) 协议与客户端通信。

### 数据类型

1. **简单字符串** (Simple Strings): `+OK\r\n`
2. **错误** (Errors): `-ERR unknown command\r\n`
3. **整数** (Integers): `:1000\r\n`
4. **批量字符串** (Bulk Strings): `$6\r\nfoobar\r\n`
5. **数组** (Arrays): `*2\r\n$3\r\nfoo\r\n$3\r\nbar\r\n`

### 空值表示

- Null Bulk String: `$-1\r\n`
- Null Array: `*-1\r\n`

---

## 性能考虑

1. **连接复用**: 建议使用连接池
2. **批量操作**: 使用支持多个参数的命令(如 DEL, SADD)
3. **集群模式**: 注意键的分布,避免热点
4. **超时设置**: 合理设置客户端超时时间

---

## 限制

1. 集群模式不支持多数据库
2. 不支持事务(MULTI/EXEC)
3. 不支持发布/订阅(PUB/SUB)
4. 不支持 Lua 脚本(EVAL/EVALSHA)
5. 部分高级命令未实现

---

## 更多信息

如需了解更多信息,请参考:
- [Redis 官方文档](https://redis.io/commands)
- [RESP 协议规范](https://redis.io/topics/protocol)

