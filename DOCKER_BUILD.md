# Docker Multi-Platform Build and Release Guide

[English Version](DOCKER_BUILD.md) | [中文文档](DOCKER_BUILD.zh.md)

Quick guide: Use Docker Buildx to build multi-platform images and publish them to Docker Hub (`reesesys/redis-proxy`).

## 🚀 Quick Start

### 1. Configure Docker Hub Access Token

```bash
# Copy the configuration template
cp .env.docker .env.docker.local

# Edit the configuration file
vim .env.docker.local
```

Fill in your information:
```bash
VERSION=v1.0.0
DOCKERHUB_USERNAME=your-username
DOCKERHUB_TOKEN=dckr_pat_xxxxxxxxxxxxx
```

**Get an access token**:
1. Visit https://hub.docker.com/settings/security
2. Click "New Access Token"
3. Enter a description and select "Read, Write, Delete" permissions
4. Copy the generated token

### 2. Local Build Test

```bash
# Load environment variables
source .env.docker.local

# Local build (without pushing)
./docker-build.sh
```

### 3. Push to Docker Hub

```bash
# Method 1: Use the quick push script (recommended)
./docker-push.sh v1.0.0

# Method 2: Manually load configuration
source .env.docker.local
./docker-build.sh --push --version v1.0.0

# Method 3: Use Makefile
make docker-build-push VERSION=v1.0.0
```

---

## 📋 Supported Platforms

- `linux/amd64` - x86_64 (servers, PCs)
- `linux/arm64` - ARM64 (Apple Silicon, Raspberry Pi 4/5)
- `linux/arm/v7` - ARMv7 (Raspberry Pi 2/3)

---

## 🛠️ Usage

### Method 1: Use the quick push script (recommended)

The easiest way, automatically loads the configuration:

```bash
# Push to Docker Hub
./docker-push.sh v1.0.0

# Use the default version (latest)
./docker-push.sh
```

### Method 2: Use the build script

More control options:

```bash
# Load configuration first
source .env.docker.local

# View help
./docker-build.sh --help

# Local build
./docker-build.sh

# Build and push
./docker-build.sh --push --version v1.0.0

# Build specific platforms
./docker-build.sh --platforms linux/amd64,linux/arm64

# Do not use cache
./docker-build.sh --no-cache --push
```

### Method 3: Use Makefile

Integrate into the development workflow:

```bash
# View all commands
make help

# Local build
make docker-build

# Build and push
make docker-build-push VERSION=v1.0.0

# Full release process (test, compile, build, push)
make release-docker VERSION=v1.0.0
```

---

## 📝 Command Options

| Option | Description |
|------|------|
| `-v, --version VERSION` | Specify the version number (default: latest) |
| `-p, --push` | Build and push to Docker Hub |
| `-l, --load` | Build and load to local Docker |
| `--no-cache` | Do not use cache |
| `--platforms PLATFORMS` | Specify the target platforms |
| `-h, --help` | Show help information |

---

## 🌟 Usage Examples

### Example 1: Development Testing

```bash
# Local build for a single platform (quick test)
./docker-build.sh --platforms linux/amd64 --load

# Run container for testing
docker run --rm redis-proxy:latest --version
```

### Example 2: Releasing a New Version

```bash
# 1. Load configuration
source .env.docker.local

# 2. Build and push
./docker-build.sh --push --version v1.2.3

# 3. Verify
docker pull your-username/redis-proxy:v1.2.3
```

### Example 3: Using Git Tags

```bash
# 1. Create a Git tag
git tag v1.0.0
git push origin v1.0.0

# 2. Build using the tag version
VERSION=$(git describe --tags) ./docker-build.sh --push
```

### Example 4: CI/CD Integration

```bash
#!/bin/bash
# Use in CI/CD

# Set environment variables
export DOCKERHUB_USERNAME=$CI_DOCKERHUB_USERNAME
export DOCKERHUB_TOKEN=$CI_DOCKERHUB_TOKEN
export VERSION=$CI_COMMIT_TAG

# Build and push
./docker-build.sh --push --version $VERSION
```

---

## 🔧 Troubleshooting

### Problem 1: Builder creation failed

```bash
# Remove the old builder
docker buildx rm multiarch-builder

# Rerun the script
./docker-build.sh
```

### Problem 2: Cross-platform build failed

```bash
# Install QEMU
docker run --privileged --rm tonistiigi/binfmt --install all

# Verify
docker buildx ls
```

### Problem 3: Authentication failed

```bash
# Check environment variables
echo $DOCKERHUB_TOKEN

# Test login manually
docker login -u $DOCKERHUB_USERNAME

# Reload configuration
source .env.docker.local
```

### Problem 4: Insufficient disk space

```bash
# Clean up unused images
docker system prune -a

# Clean up build cache
docker buildx prune -a
```

---

## 📦 Pulling the Image

After the build is complete, users can pull the image like this:

```bash
# Pull a specific version
docker pull reesesys/redis-proxy:latest

# Pull the latest version
docker pull reesesys/redis-proxy:latest

# Run the container
docker run -d \
  --name redis-proxy \
  -p 16379:16379 \
  -p 9121:9121 \
  -e REDIS_HOST=your-redis-host \
  -e REDIS_PORT=6379 \
  -e REDIS_PASSWORD=your-password \
  reesesys/redis-proxy:latest
```

---

## 🔐 Security Best Practices

1. **Do not commit passwords**
   - Use `.env.docker.local` to store sensitive information
   - Already excluded in `.gitignore`

2. **Use access tokens**
   - Do not use your Docker Hub password
   - Using access tokens is more secure

3. **Rotate tokens regularly**
   - It is recommended to change them every 3-6 months
   - Revoke immediately if leaked

4. **Principle of least privilege**
   - Create different tokens for different projects
   - Grant only the necessary permissions

---

## 📚 Related Documents

- [Dockerfile](./Dockerfile) - Docker image build file
- [README.md](./README.md) - Main project documentation
- [DEPLOYMENT.md](./docs/DEPLOYMENT.md) - Complete deployment guide
- [Docker Buildx Official Documentation](https://docs.docker.com/buildx/)

---

## ❓ Frequently Asked Questions

**Q: Why use Buildx?**
A: Buildx supports multi-platform builds, allowing you to generate images for multiple architectures with a single build.

**Q: How long does the build take?**
A: The first build takes about 5-10 minutes. Subsequent builds with cache take about 1-2 minutes.

**Q: Can I build for a single platform?**
A: Yes, use `--platforms linux/amd64` to specify a single platform.

**Q: How do I view the build logs?**
A: The script displays the build logs in real-time, including colored output.

**Q: Is it possible to use a private repository?**
A: Yes, as long as the access token is configured correctly.

---

## 💡 Tips

- For the first build, it is recommended to test without pushing using `./docker-build.sh`
- Use `--load` to load the image into your local Docker
- It is recommended to follow semantic versioning for version numbers (e.g., v1.2.3)
- Each version will push both the `vX.X.X` and `latest` tags

---

**Happy building!** 🎉
