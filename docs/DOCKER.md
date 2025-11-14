# Docker 多平台构建和发布指南

本文档详细说明如何使用 Docker Buildx 构建多平台镜像并发布到多个容器镜像仓库。

## 目录

- [前置要求](#前置要求)
- [快速开始](#快速开始)
- [配置说明](#配置说明)
- [构建脚本使用](#构建脚本使用)
- [Makefile 使用](#makefile-使用)
- [镜像仓库配置](#镜像仓库配置)
- [常见问题](#常见问题)

---

## 前置要求

### 1. 安装 Docker

确保已安装 Docker 20.10 或更高版本:

```bash
docker --version
```

### 2. 启用 Docker Buildx

Docker Buildx 在 Docker 19.03+ 中默认包含:

```bash
# 检查 Buildx 是否可用
docker buildx version

# 如果不可用，启用实验性功能
export DOCKER_CLI_EXPERIMENTAL=enabled
```

### 3. 配置 QEMU (可选，用于跨平台构建)

如果需要在 x86_64 机器上构建 ARM 镜像:

```bash
# 安装 QEMU
docker run --privileged --rm tonistiigi/binfmt --install all

# 验证支持的平台
docker buildx ls
```

---

## 快速开始

### 1. 配置环境变量

复制并编辑配置文件:

```bash
# 复制配置模板
cp .env.docker .env.docker.local

# 编辑配置文件，填入你的仓库信息
vim .env.docker.local
```

### 2. 本地构建测试

```bash
# 本地构建 (不推送)
./docker-build.sh

# 或使用 Makefile
make docker-build
```

### 3. 推送到仓库

```bash
# 加载环境变量
source .env.docker.local

# 推送到所有配置的仓库
./docker-build.sh --push --version v1.0.0

# 或使用 Makefile
make docker-build-push VERSION=v1.0.0
```

---

## 配置说明

### 环境变量文件 (.env.docker)

```bash
# 镜像版本
VERSION=v1.0.0

# Docker Hub
DOCKERHUB_USERNAME=your-username
DOCKERHUB_TOKEN=your-token

# 阿里云
ALIYUN_REGISTRY=registry.cn-hangzhou.aliyuncs.com
ALIYUN_NAMESPACE=your-namespace
ALIYUN_USERNAME=your-username
ALIYUN_PASSWORD=your-password

# 腾讯云
TENCENT_REGISTRY=ccr.ccs.tencentyun.com
TENCENT_NAMESPACE=your-namespace
TENCENT_USERNAME=your-username
TENCENT_PASSWORD=your-password

# 华为云
HUAWEI_REGISTRY=swr.cn-north-4.myhuaweicloud.com
HUAWEI_NAMESPACE=your-namespace
HUAWEI_USERNAME=your-username
HUAWEI_PASSWORD=your-password

# 构建平台
PLATFORMS=linux/amd64,linux/arm64,linux/arm/v7
```

### 获取访问令牌

#### Docker Hub

1. 访问 https://hub.docker.com/settings/security
2. 点击 "New Access Token"
3. 输入描述并生成
4. 复制令牌到 `DOCKERHUB_TOKEN`

#### 阿里云

1. 访问 https://cr.console.aliyun.com/
2. 进入"访问凭证"
3. 设置固定密码或使用临时密码
4. 填入 `ALIYUN_USERNAME` 和 `ALIYUN_PASSWORD`

#### 腾讯云

1. 访问 https://console.cloud.tencent.com/tcr
2. 进入"访问凭证"
3. 创建访问凭证
4. 填入 `TENCENT_USERNAME` 和 `TENCENT_PASSWORD`

#### 华为云

1. 访问 https://console.huaweicloud.com/swr/
2. 进入"我的凭证"
3. 创建或查看登录指令
4. 填入 `HUAWEI_USERNAME` 和 `HUAWEI_PASSWORD`

---

## 构建脚本使用

### 基本用法

```bash
./docker-build.sh [选项]
```

### 常用选项

| 选项 | 说明 |
|------|------|
| `-v, --version VERSION` | 指定版本号 |
| `-p, --push` | 构建并推送镜像 |
| `-l, --load` | 构建并加载到本地 |
| `--no-cache` | 不使用缓存 |
| `--platforms PLATFORMS` | 指定目标平台 |
| `--dockerhub` | 只推送到 Docker Hub |
| `--aliyun` | 只推送到阿里云 |
| `--tencent` | 只推送到腾讯云 |
| `--huawei` | 只推送到华为云 |
| `-h, --help` | 显示帮助信息 |

### 使用示例

#### 1. 本地构建测试

```bash
# 构建所有平台
./docker-build.sh

# 构建特定平台
./docker-build.sh --platforms linux/amd64
```

#### 2. 推送到单个仓库

```bash
# 推送到 Docker Hub
./docker-build.sh --push --dockerhub --version v1.0.0

# 推送到阿里云
./docker-build.sh --push --aliyun --version v1.0.0

# 推送到腾讯云
./docker-build.sh --push --tencent --version v1.0.0

# 推送到华为云
./docker-build.sh --push --huawei --version v1.0.0
```

#### 3. 推送到多个仓库

```bash
# 推送到所有仓库
./docker-build.sh --push --version v1.0.0

# 推送到指定的多个仓库
./docker-build.sh --push --dockerhub --aliyun --version v1.0.0
```

#### 4. 不使用缓存构建

```bash
./docker-build.sh --no-cache --push --version v1.0.0
```

#### 5. 使用环境变量

```bash
# 从环境变量读取版本号
export VERSION=v1.2.3
./docker-build.sh --push

# 或者直接指定
VERSION=v1.2.3 ./docker-build.sh --push
```

---

## Makefile 使用

### 查看所有命令

```bash
make help
```

### Docker 相关命令

```bash
# 本地构建
make docker-build

# 构建并推送到所有仓库
make docker-build-push VERSION=v1.0.0

# 推送到 Docker Hub
make docker-build-dockerhub VERSION=v1.0.0

# 推送到阿里云
make docker-build-aliyun VERSION=v1.0.0

# 推送到腾讯云
make docker-build-tencent VERSION=v1.0.0

# 推送到华为云
make docker-build-huawei VERSION=v1.0.0

# 运行容器
make docker-run

# 停止容器
make docker-stop

# 查看日志
make docker-logs

# 清理镜像
make docker-clean
```

### 开发命令

```bash
# 编译项目
make build

# 运行项目
make run

# 开发模式
make dev

# 运行测试
make test

# 代码检查
make lint

# 格式化代码
make fmt

# 清理构建文件
make clean
```

### 发布命令

```bash
# 完整发布流程 (测试、编译、构建)
make release

# 发布 Docker 镜像
make release-docker VERSION=v1.0.0
```

---

## 镜像仓库配置

### Docker Hub

**优点**:
- 全球访问速度快
- 免费用户可创建无限公开仓库
- 社区活跃

**配置**:
```bash
DOCKERHUB_USERNAME=your-username
DOCKERHUB_TOKEN=your-token
```

**拉取镜像**:
```bash
docker pull your-username/redis-proxy:v1.0.0
```

---

### 阿里云容器镜像服务

**优点**:
- 国内访问速度快
- 支持私有仓库
- 与阿里云服务集成

**可用区域**:
- 杭州: `registry.cn-hangzhou.aliyuncs.com`
- 上海: `registry.cn-shanghai.aliyuncs.com`
- 北京: `registry.cn-beijing.aliyuncs.com`
- 深圳: `registry.cn-shenzhen.aliyuncs.com`

**配置**:
```bash
ALIYUN_REGISTRY=registry.cn-hangzhou.aliyuncs.com
ALIYUN_NAMESPACE=your-namespace
ALIYUN_USERNAME=your-username
ALIYUN_PASSWORD=your-password
```

**拉取镜像**:
```bash
docker pull registry.cn-hangzhou.aliyuncs.com/your-namespace/redis-proxy:v1.0.0
```

---

### 腾讯云容器镜像服务

**优点**:
- 国内访问速度快
- 与腾讯云服务集成
- 支持镜像安全扫描

**配置**:
```bash
TENCENT_REGISTRY=ccr.ccs.tencentyun.com
TENCENT_NAMESPACE=your-namespace
TENCENT_USERNAME=your-username
TENCENT_PASSWORD=your-password
```

**拉取镜像**:
```bash
docker pull ccr.ccs.tencentyun.com/your-namespace/redis-proxy:v1.0.0
```

---

### 华为云容器镜像服务

**优点**:
- 国内访问速度快
- 与华为云服务集成
- 支持镜像加速

**可用区域**:
- 北京四: `swr.cn-north-4.myhuaweicloud.com`
- 广州: `swr.cn-south-1.myhuaweicloud.com`

**配置**:
```bash
HUAWEI_REGISTRY=swr.cn-north-4.myhuaweicloud.com
HUAWEI_NAMESPACE=your-namespace
HUAWEI_USERNAME=your-username
HUAWEI_PASSWORD=your-password
```

**拉取镜像**:
```bash
docker pull swr.cn-north-4.myhuaweicloud.com/your-namespace/redis-proxy:v1.0.0
```

---

## 常见问题

### 1. 构建器创建失败

**问题**: `error: could not create a builder instance`

**解决方案**:
```bash
# 删除旧的构建器
docker buildx rm multiarch-builder

# 重新创建
docker buildx create --name multiarch-builder --driver docker-container --use
```

### 2. 跨平台构建失败

**问题**: `exec format error`

**解决方案**:
```bash
# 安装 QEMU
docker run --privileged --rm tonistiigi/binfmt --install all

# 验证
docker buildx ls
```

### 3. 推送失败: 认证错误

**问题**: `unauthorized: authentication required`

**解决方案**:
```bash
# 检查环境变量是否正确
echo $DOCKERHUB_TOKEN

# 手动登录测试
docker login -u $DOCKERHUB_USERNAME

# 重新加载环境变量
source .env.docker.local
```

### 4. 构建速度慢

**优化方案**:

1. **使用缓存**:
```bash
# 启用缓存 (默认)
./docker-build.sh --push
```

2. **减少构建平台**:
```bash
# 只构建 amd64
./docker-build.sh --platforms linux/amd64 --push
```

3. **使用国内镜像源**:

在 Dockerfile 中添加:
```dockerfile
# 使用国内 Go 代理
ENV GOPROXY=https://goproxy.cn,direct
```

### 5. 磁盘空间不足

**解决方案**:
```bash
# 清理未使用的镜像
docker system prune -a

# 清理构建缓存
docker buildx prune -a
```

### 6. 版本号管理

**使用 Git 标签**:
```bash
# 创建标签
git tag v1.0.0

# 推送标签
git push origin v1.0.0

# 使用标签构建
VERSION=$(git describe --tags --always) ./docker-build.sh --push
```

---

## 最佳实践

### 1. 版本号规范

使用语义化版本 (Semantic Versioning):

- `v1.0.0` - 主版本.次版本.修订号
- `v1.0.0-beta.1` - 预发布版本
- `v1.0.0+20231115` - 构建元数据

### 2. 标签策略

为每个版本创建多个标签:

```bash
# 完整版本号
redis-proxy:v1.2.3

# 主版本号
redis-proxy:v1

# latest 标签
redis-proxy:latest
```

### 3. 多仓库发布

建议同时推送到:
- Docker Hub (国际用户)
- 阿里云/腾讯云/华为云 (国内用户)

### 4. 自动化构建

使用 Makefile 简化构建流程:

```bash
# 一键发布
make release-docker VERSION=v1.0.0
```

### 5. 安全性

- 不要将密码提交到版本控制
- 使用访问令牌而不是密码
- 定期轮换访问令牌
- 使用 `.env.docker.local` 存储敏感信息

---

## 参考资料

- [Docker Buildx 文档](https://docs.docker.com/buildx/working-with-buildx/)
- [多平台构建指南](https://docs.docker.com/build/building/multi-platform/)
- [Docker Hub](https://hub.docker.com/)
- [阿里云容器镜像服务](https://help.aliyun.com/product/60716.html)
- [腾讯云容器镜像服务](https://cloud.tencent.com/document/product/1141)
- [华为云容器镜像服务](https://support.huaweicloud.com/swr/index.html)

