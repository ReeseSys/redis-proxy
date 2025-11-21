# Docker Multi-Platform Build and Release Guide

This document details how to use Docker Buildx to build multi-platform images and publish them to multiple container image registries.

## Table of Contents

- [Prerequisites](#prerequisites)
- [Quick Start](#quick-start)
- [Configuration](#configuration)
- [Build Script Usage](#build-script-usage)
- [Makefile Usage](#makefile-usage)
- [Image Registry Configuration](#image-registry-configuration)
- [FAQ](#faq)

---

## Prerequisites

### 1. Install Docker

Ensure you have Docker 20.10 or later installed:

```bash
docker --version
```

### 2. Enable Docker Buildx

Docker Buildx is included by default in Docker 19.03+:

```bash
# Check if Buildx is available
docker buildx version

# If not available, enable experimental features
export DOCKER_CLI_EXPERIMENTAL=enabled
```

### 3. Configure QEMU (Optional, for cross-platform builds)

If you need to build ARM images on an x86_64 machine:

```bash
# Install QEMU
docker run --privileged --rm tonistiigi/binfmt --install all

# Verify supported platforms
docker buildx ls
```

---

## Quick Start

### 1. Configure Environment Variables

Copy and edit the configuration file:

```bash
# Copy the configuration template
cp .env.docker .env.docker.local

# Edit the configuration file and fill in your registry information
vim .env.docker.local
```

### 2. Local Build Test

```bash
# Local build (without pushing)
./docker-build.sh

# Or use Makefile
make docker-build
```

### 3. Push to Registry

```bash
# Load environment variables
source .env.docker.local

# Push to all configured registries
./docker-build.sh --push --version v1.0.0

# Or use Makefile
make docker-build-push VERSION=v1.0.0
```

---

## Configuration

### Environment Variable File (.env.docker)

```bash
# Image version
VERSION=v1.0.0

# Docker Hub
DOCKERHUB_USERNAME=your-username
DOCKERHUB_TOKEN=your-token

# Alibaba Cloud
ALIYUN_REGISTRY=registry.cn-hangzhou.aliyuncs.com
ALIYUN_NAMESPACE=your-namespace
ALIYUN_USERNAME=your-username
ALIYUN_PASSWORD=your-password

# Tencent Cloud
TENCENT_REGISTRY=ccr.ccs.tencentyun.com
TENCENT_NAMESPACE=your-namespace
TENCENT_USERNAME=your-username
TENCENT_PASSWORD=your-password

# Huawei Cloud
HUAWEI_REGISTRY=swr.cn-north-4.myhuaweicloud.com
HUAWEI_NAMESPACE=your-namespace
HUAWEI_USERNAME=your-username
HUAWEI_PASSWORD=your-password

# Build platforms
PLATFORMS=linux/amd64,linux/arm64,linux/arm/v7
```

### Obtaining Access Tokens

#### Docker Hub

1. Visit https://hub.docker.com/settings/security
2. Click "New Access Token"
3. Enter a description and generate
4. Copy the token to `DOCKERHUB_TOKEN`

#### Alibaba Cloud

1. Visit https://cr.console.aliyun.com/
2. Go to "Access Credentials"
3. Set a fixed password or use a temporary one
4. Fill in `ALIYUN_USERNAME` and `ALIYUN_PASSWORD`

#### Tencent Cloud

1. Visit https://console.cloud.tencent.com/tcr
2. Go to "Access Credentials"
3. Create access credentials
4. Fill in `TENCENT_USERNAME` and `TENCENT_PASSWORD`

#### Huawei Cloud

1. Visit https://console.huaweicloud.com/swr/
2. Go to "My Credentials"
3. Create or view login commands
4. Fill in `HUAWEI_USERNAME` and `HUAWEI_PASSWORD`

---

## Build Script Usage

### Basic Usage

```bash
./docker-build.sh [options]
```

### Common Options

| Option | Description |
|------|------|
| `-v, --version VERSION` | Specify version number |
| `-p, --push` | Build and push image |
| `-l, --load` | Build and load to local |
| `--no-cache` | Do not use cache |
| `--platforms PLATFORMS` | Specify target platforms |
| `--dockerhub` | Push only to Docker Hub |
| `--aliyun` | Push only to Alibaba Cloud |
| `--tencent` | Push only to Tencent Cloud |
| `--huawei` | Push only to Huawei Cloud |
| `-h, --help` | Show help message |

### Usage Examples

#### 1. Local Build Test

```bash
# Build all platforms
./docker-build.sh

# Build a specific platform
./docker-build.sh --platforms linux/amd64
```

#### 2. Push to a Single Registry

```bash
# Push to Docker Hub
./docker-build.sh --push --dockerhub --version v1.0.0

# Push to Alibaba Cloud
./docker-build.sh --push --aliyun --version v1.0.0

# Push to Tencent Cloud
./docker-build.sh --push --tencent --version v1.0.0

# Push to Huawei Cloud
./docker-build.sh --push --huawei --version v1.0.0
```

#### 3. Push to Multiple Registries

```bash
# Push to all registries
./docker-build.sh --push --version v1.0.0

# Push to specified multiple registries
./docker-build.sh --push --dockerhub --aliyun --version v1.0.0
```

#### 4. Build without Cache

```bash
./docker-build.sh --no-cache --push --version v1.0.0
```

#### 5. Using Environment Variables

```bash
# Read version number from environment variable
export VERSION=v1.2.3
./docker-build.sh --push

# Or specify directly
VERSION=v1.2.3 ./docker-build.sh --push
```

---

## Makefile Usage

### View All Commands

```bash
make help
```

### Docker Related Commands

```bash
# Local build
make docker-build

# Build and push to all registries
make docker-build-push VERSION=v1.0.0

# Push to Docker Hub
make docker-build-dockerhub VERSION=v1.0.0

# Push to Alibaba Cloud
make docker-build-aliyun VERSION=v1.0.0

# Push to Tencent Cloud
make docker-build-tencent VERSION=v1.0.0

# Push to Huawei Cloud
make docker-build-huawei VERSION=v1.0.0

# Run container
make docker-run

# Stop container
make docker-stop

# View logs
make docker-logs

# Clean images
make docker-clean
```

### Development Commands

```bash
# Compile project
make build

# Run project
make run

# Development mode
make dev

# Run tests
make test

# Code linting
make lint

# Format code
make fmt

# Clean build files
make clean
```

### Release Commands

```bash
# Full release process (test, compile, build)
make release

# Release Docker image
make release-docker VERSION=v1.0.0
```

---

## Image Registry Configuration

### Docker Hub

**Advantages**:
- Fast global access
- Unlimited public repositories for free users
- Active community

**Configuration**:
```bash
DOCKERHUB_USERNAME=your-username
DOCKERHUB_TOKEN=your-token
```

**Pull Image**:
```bash
docker pull your-username/redis-proxy:v1.0.0
```

---

### Alibaba Cloud Container Registry

**Advantages**:
- Fast access within China
- Supports private repositories
- Integrates with Alibaba Cloud services

**Available Regions**:
- Hangzhou: `registry.cn-hangzhou.aliyuncs.com`
- Shanghai: `registry.cn-shanghai.aliyuncs.com`
- Beijing: `registry.cn-beijing.aliyuncs.com`
- Shenzhen: `registry.cn-shenzhen.aliyuncs.com`

**Configuration**:
```bash
ALIYUN_REGISTRY=registry.cn-hangzhou.aliyuncs.com
ALIYUN_NAMESPACE=your-namespace
ALIYUN_USERNAME=your-username
ALIYUN_PASSWORD=your-password
```

**Pull Image**:
```bash
docker pull registry.cn-hangzhou.aliyuncs.com/your-namespace/redis-proxy:v1.0.0
```

---

### Tencent Cloud Container Registry

**Advantages**:
- Fast access within China
- Integrates with Tencent Cloud services
- Supports image security scanning

**Configuration**:
```bash
TENCENT_REGISTRY=ccr.ccs.tencentyun.com
TENCENT_NAMESPACE=your-namespace
TENCENT_USERNAME=your-username
TENCENT_PASSWORD=your-password
```

**Pull Image**:
```bash
docker pull ccr.ccs.tencentyun.com/your-namespace/redis-proxy:v1.0.0
```

---

### Huawei Cloud Container Registry

**Advantages**:
- Fast access within China
- Integrates with Huawei Cloud services
- Supports image acceleration

**Available Regions**:
- Beijing 4: `swr.cn-north-4.myhuaweicloud.com`
- Guangzhou: `swr.cn-south-1.myhuaweicloud.com`

**Configuration**:
```bash
HUAWEI_REGISTRY=swr.cn-north-4.myhuaweicloud.com
HUAWEI_NAMESPACE=your-namespace
HUAWEI_USERNAME=your-username
HUAWEI_PASSWORD=your-password
```

**Pull Image**:
```bash
docker pull swr.cn-north-4.myhuaweicloud.com/your-namespace/redis-proxy:v1.0.0
```

---

## FAQ

### 1. Builder Creation Failed

**Problem**: `error: could not create a builder instance`

**Solution**:
```bash
# Remove the old builder
docker buildx rm multiarch-builder

# Recreate it
docker buildx create --name multiarch-builder --driver docker-container --use
```

### 2. Cross-platform Build Failed

**Problem**: `exec format error`

**Solution**:
```bash
# Install QEMU
docker run --privileged --rm tonistiigi/binfmt --install all

# Verify
docker buildx ls
```

### 3. Push Failed: Authentication Error

**Problem**: `unauthorized: authentication required`

**Solution**:
```bash
# Check if environment variables are correct
echo $DOCKERHUB_TOKEN

# Test login manually
docker login -u $DOCKERHUB_USERNAME

# Reload environment variables
source .env.docker.local
```

### 4. Slow Build Speed

**Optimization**:

1. **Use Cache**:
```bash
# Enable cache (default)
./docker-build.sh --push
```

2. **Reduce Build Platforms**:
```bash
# Build only for amd64
./docker-build.sh --platforms linux/amd64 --push
```

3. **Use a Domestic Mirror Source**:

Add to Dockerfile:
```dockerfile
# Use a domestic Go proxy
ENV GOPROXY=https://goproxy.cn,direct
```

### 5. Insufficient Disk Space

**Solution**:
```bash
# Clean up unused images
docker system prune -a

# Clean up build cache
docker buildx prune -a
```

### 6. Version Number Management

**Using Git Tags**:
```bash
# Create a tag
git tag v1.0.0

# Push the tag
git push origin v1.0.0

# Build using the tag
VERSION=$(git describe --tags --always) ./docker-build.sh --push
```

---

## Best Practices

### 1. Versioning Specification

Use Semantic Versioning:

- `v1.0.0` - Major.Minor.Patch
- `v1.0.0-beta.1` - Pre-release version
- `v1.0.0+20231115` - Build metadata

### 2. Tagging Strategy

Create multiple tags for each version:

```bash
# Full version number
redis-proxy:v1.2.3

# Major version number
redis-proxy:v1

# latest tag
redis-proxy:latest
```

### 3. Multi-Registry Publishing

It is recommended to push to:
- Docker Hub (for international users)
- Alibaba Cloud/Tencent Cloud/Huawei Cloud (for users in China)

### 4. Automated Builds

Use Makefile to simplify the build process:

```bash
# One-click release
make release-docker VERSION=v1.0.0
```

### 5. Security

- Do not commit passwords to version control
- Use access tokens instead of passwords
- Rotate access tokens regularly
- Use `.env.docker.local` to store sensitive information

---

## References

- [Docker Buildx Documentation](https://docs.docker.com/buildx/working-with-buildx/)
- [Multi-platform Build Guide](https://docs.docker.com/build/building/multi-platform/)
- [Docker Hub](https://hub.docker.com/)
- [Alibaba Cloud Container Registry](https://help.aliyun.com/product/60716.html)
- [Tencent Cloud Container Registry](https://cloud.tencent.com/document/product/1141)
- [Huawei Cloud Container Registry](https://support.huaweicloud.com/swr/index.html)
