# 贡献指南

感谢你对 Redis Proxy 项目的关注!本文档将指导你如何为项目做出贡献。

## 目录

- [行为准则](#行为准则)
- [如何贡献](#如何贡献)
- [开发环境设置](#开发环境设置)
- [代码规范](#代码规范)
- [提交规范](#提交规范)
- [Pull Request 流程](#pull-request-流程)
- [问题报告](#问题报告)
- [功能请求](#功能请求)

---

## 行为准则

### 我们的承诺

为了营造一个开放和友好的环境,我们承诺:

- 尊重不同的观点和经验
- 优雅地接受建设性的批评
- 关注对社区最有利的事情
- 对其他社区成员表示同理心

### 我们的标准

**积极行为示例**:
- 使用友好和包容的语言
- 尊重不同的观点和经验
- 优雅地接受建设性批评
- 关注对社区最有利的事情

**不可接受的行为**:
- 使用性化的语言或图像
- 人身攻击或侮辱性评论
- 公开或私下骚扰
- 未经许可发布他人的私人信息

---

## 如何贡献

### 贡献方式

你可以通过以下方式为项目做出贡献:

1. **报告 Bug**: 发现问题并提交 Issue
2. **建议功能**: 提出新功能或改进建议
3. **编写代码**: 修复 Bug 或实现新功能
4. **改进文档**: 完善文档、修正错误
5. **代码审查**: 审查其他人的 Pull Request
6. **分享项目**: 向他人推荐项目

---

## 开发环境设置

### 前置要求

- Go 1.23.5 或更高版本
- Git
- Redis 服务器 (用于测试)
- 代码编辑器 (推荐 VS Code 或 GoLand)

### 设置步骤

1. **Fork 项目**

访问项目页面,点击右上角的 "Fork" 按钮。

2. **克隆仓库**

```bash
git clone https://github.com/YOUR_USERNAME/redis-proxy.git
cd redis-proxy
```

3. **添加上游仓库**

```bash
git remote add upstream https://github.com/ORIGINAL_OWNER/redis-proxy.git
```

4. **安装依赖**

```bash
go mod download
```

5. **配置环境**

```bash
cp .env.example .env
# 编辑 .env 文件,配置 Redis 连接信息
```

6. **运行项目**

```bash
go run main.go
```

7. **测试连接**

```bash
redis-cli -p 16379
127.0.0.1:16379> PING
PONG
```

---

## 代码规范

### Go 代码风格

遵循 [Effective Go](https://golang.org/doc/effective_go.html) 和 [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments)。

#### 命名规范

```go
// 包名: 小写,单个单词
package proxy

// 导出的类型: 大写开头,驼峰命名
type Server struct {}

// 未导出的类型: 小写开头,驼峰命名
type redisCache struct {}

// 导出的函数: 大写开头,驼峰命名
func NewServer() *Server {}

// 未导出的函数: 小写开头,驼峰命名
func handleConnection() {}

// 常量: 大写开头,驼峰命名
const MaxConnections = 1000

// 变量: 驼峰命名
var globalCache Cache
```

#### 注释规范

```go
// Server 表示 Redis 代理服务器
// 它负责接受客户端连接并转发请求到 Redis
type Server struct {
    listener net.Listener
}

// NewServer 创建一个新的服务器实例
// listenAddr 是监听地址,格式为 "host:port"
// 返回 Server 实例和可能的错误
func NewServer(listenAddr string) (*Server, error) {
    // 实现...
}
```

#### 错误处理

```go
// ✅ 好的做法
result, err := doSomething()
if err != nil {
    return nil, fmt.Errorf("failed to do something: %w", err)
}

// ❌ 不好的做法
result, _ := doSomething()  // 忽略错误
```

#### 代码组织

```go
package proxy

import (
    // 标准库
    "context"
    "fmt"
    "net"
    
    // 第三方库
    "github.com/redis/go-redis/v9"
    
    // 项目内部包
    "redis-proxy/cache"
    "redis-proxy/config"
)

// 常量定义
const (
    DefaultPort = 16379
)

// 类型定义
type Server struct {
    // ...
}

// 构造函数
func NewServer() *Server {
    // ...
}

// 方法
func (s *Server) Start() error {
    // ...
}

// 辅助函数
func parseCommand() {}
```

### 格式化

使用 `gofmt` 或 `goimports` 格式化代码:

```bash
# 格式化所有文件
gofmt -w .

# 或使用 goimports (会自动添加/删除导入)
goimports -w .
```

### 代码检查

使用 `golint` 和 `go vet` 检查代码:

```bash
# 安装工具
go install golang.org/x/lint/golint@latest

# 运行检查
golint ./...
go vet ./...
```

### 单元测试

编写单元测试,测试覆盖率应达到 80% 以上:

```go
// proxy/redis_test.go
package proxy

import (
    "testing"
)

func TestNewServer(t *testing.T) {
    server, err := NewServer(":16379")
    if err != nil {
        t.Fatalf("NewServer failed: %v", err)
    }
    if server == nil {
        t.Fatal("Expected non-nil server")
    }
}

func TestHandleCommand(t *testing.T) {
    tests := []struct {
        name    string
        cmd     []string
        wantErr bool
    }{
        {
            name:    "PING command",
            cmd:     []string{"PING"},
            wantErr: false,
        },
        {
            name:    "Empty command",
            cmd:     []string{},
            wantErr: true,
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            // 测试逻辑
        })
    }
}
```

运行测试:

```bash
# 运行所有测试
go test ./...

# 运行测试并显示覆盖率
go test -cover ./...

# 生成覆盖率报告
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

---

## 提交规范

### Commit Message 格式

使用 [Conventional Commits](https://www.conventionalcommits.org/) 规范:

```
<type>(<scope>): <subject>

<body>

<footer>
```

#### Type 类型

- `feat`: 新功能
- `fix`: Bug 修复
- `docs`: 文档更新
- `style`: 代码格式调整(不影响功能)
- `refactor`: 重构(既不是新功能也不是 Bug 修复)
- `perf`: 性能优化
- `test`: 测试相关
- `chore`: 构建过程或辅助工具的变动

#### Scope 范围

- `proxy`: 代理服务器
- `cache`: 缓存层
- `config`: 配置管理
- `docs`: 文档
- `deps`: 依赖更新

#### 示例

```bash
# 新功能
git commit -m "feat(proxy): add support for MGET command"

# Bug 修复
git commit -m "fix(cache): fix connection pool leak"

# 文档更新
git commit -m "docs: update installation guide"

# 重构
git commit -m "refactor(proxy): simplify command parsing logic"

# 性能优化
git commit -m "perf(cache): optimize connection pool size"
```

### 提交最佳实践

1. **原子性提交**: 每个提交只做一件事
2. **清晰的消息**: 描述做了什么和为什么
3. **小而频繁**: 避免大型提交
4. **测试通过**: 提交前确保测试通过

---

## Pull Request 流程

### 1. 创建分支

```bash
# 更新主分支
git checkout main
git pull upstream main

# 创建新分支
git checkout -b feature/your-feature-name
```

### 2. 开发和测试

```bash
# 编写代码
# ...

# 运行测试
go test ./...

# 运行代码检查
golint ./...
go vet ./...

# 格式化代码
gofmt -w .
```

### 3. 提交更改

```bash
git add .
git commit -m "feat(proxy): add your feature"
```

### 4. 推送到 Fork

```bash
git push origin feature/your-feature-name
```

### 5. 创建 Pull Request

1. 访问你的 Fork 页面
2. 点击 "New Pull Request"
3. 选择你的分支
4. 填写 PR 描述

### PR 描述模板

```markdown
## 描述
简要描述这个 PR 做了什么。

## 变更类型
- [ ] Bug 修复
- [ ] 新功能
- [ ] 重构
- [ ] 文档更新
- [ ] 性能优化

## 相关 Issue
Closes #123

## 测试
描述你如何测试这些更改。

## 检查清单
- [ ] 代码遵循项目规范
- [ ] 已添加/更新测试
- [ ] 所有测试通过
- [ ] 已更新文档
- [ ] 提交消息符合规范
```

### 6. 代码审查

- 响应审查意见
- 进行必要的修改
- 推送更新

```bash
git add .
git commit -m "fix: address review comments"
git push origin feature/your-feature-name
```

### 7. 合并

PR 被批准后,维护者会合并你的代码。

---

## 问题报告

### 报告 Bug

使用 Issue 模板报告 Bug:

```markdown
## Bug 描述
清晰简洁地描述 Bug。

## 复现步骤
1. 执行 '...'
2. 点击 '...'
3. 看到错误

## 期望行为
描述你期望发生什么。

## 实际行为
描述实际发生了什么。

## 环境信息
- OS: [e.g. macOS 12.0]
- Go 版本: [e.g. 1.23.5]
- Redis 版本: [e.g. 7.0]
- Redis Proxy 版本: [e.g. 1.0.0]

## 日志
粘贴相关的日志输出。

## 截图
如果适用,添加截图。

## 额外信息
其他有助于解决问题的信息。
```

### 报告前检查

- [ ] 搜索现有 Issue,避免重复
- [ ] 使用最新版本
- [ ] 提供完整的复现步骤
- [ ] 包含相关日志和错误信息

---

## 功能请求

### 提出新功能

使用 Issue 模板提出功能请求:

```markdown
## 功能描述
清晰简洁地描述你想要的功能。

## 使用场景
描述这个功能的使用场景。

## 期望行为
描述你期望这个功能如何工作。

## 替代方案
描述你考虑过的替代方案。

## 额外信息
其他有助于理解这个功能的信息。
```

### 功能请求指南

1. **清晰描述**: 说明功能的目的和价值
2. **使用场景**: 提供具体的使用案例
3. **可行性**: 考虑实现的可行性
4. **向后兼容**: 考虑对现有功能的影响

---

## 开发工具

### 推荐的 VS Code 扩展

- Go (golang.go)
- Go Test Explorer (ethan-reesor.vscode-go-test-adapter)
- GitLens (eamodio.gitlens)
- Docker (ms-azuretools.vscode-docker)

### VS Code 配置

`.vscode/settings.json`:

```json
{
  "go.useLanguageServer": true,
  "go.lintTool": "golangci-lint",
  "go.lintOnSave": "package",
  "go.formatTool": "goimports",
  "editor.formatOnSave": true,
  "go.testFlags": ["-v"],
  "go.coverOnSave": true
}
```

---

## 发布流程

### 版本号规范

遵循 [Semantic Versioning](https://semver.org/):

- **主版本号** (MAJOR): 不兼容的 API 变更
- **次版本号** (MINOR): 向后兼容的功能新增
- **修订号** (PATCH): 向后兼容的 Bug 修复

示例: `v1.2.3`

### 发布检查清单

- [ ] 所有测试通过
- [ ] 更新 CHANGELOG.md
- [ ] 更新版本号
- [ ] 创建 Git tag
- [ ] 构建 Docker 镜像
- [ ] 发布 GitHub Release

---

## 社区

### 获取帮助

- 提交 Issue
- 查看文档
- 参与讨论

### 保持联系

- GitHub: [项目地址]
- 邮件: [联系邮箱]

---

## 许可证

通过贡献代码,你同意你的贡献将在 MIT 许可证下发布。

---

## 致谢

感谢所有为项目做出贡献的人!

---

**再次感谢你的贡献!** 🎉

