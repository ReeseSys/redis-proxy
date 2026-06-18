#!/bin/bash

# ==========================================
# Docker 多平台构建和发布脚本
# Docker Multi-platform Build and Publish Script
# ==========================================
# 使用 Docker Buildx 构建多架构镜像并推送到多个镜像仓库
# Use Docker Buildx to build multi-architecture images and push them to multiple image repositories
# ==========================================

# 遇到错误立即退出
# Exit immediately if a command exits with a non-zero status.
set -e

# 颜色定义
# Color definitions
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 日志函数
# Log functions
log_info() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

log_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

log_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# ==========================================
# 配置区域
# Configuration Area
# ==========================================

source .env.docker.local

# 项目信息
# Project information
PROJECT_NAME="redis-proxy"
VERSION="${VERSION:-latest}"  # 从环境变量获取版本号，默认为 latest
                              # Get version from environment variable, default to latest

# 支持的平台
# Supported platforms
PLATFORMS="${PLATFORMS:-linux/amd64,linux/arm64,linux/arm/v7}"

# 镜像仓库配置
# Image repository configuration
# Docker Hub
DOCKERHUB_USERNAME="${DOCKERHUB_USERNAME:-your-dockerhub-username}"
DOCKERHUB_REPO="${DOCKERHUB_USERNAME}/${PROJECT_NAME}"

# 构建选项
# Build options
PUSH="${PUSH:-false}"  # 是否推送镜像
                       # Whether to push the image
LOAD="${LOAD:-false}"  # 是否加载到本地 Docker
                       # Whether to load into local Docker
CACHE="${CACHE:-true}" # 是否使用缓存
                       # Whether to use cache

# ==========================================
# 语言和本地化
# Language and Localization
# ==========================================
# 从系统环境变量中提取语言代码 (例如 en_US.UTF-8 -> en)
# Extract language code from system environment variables (e.g., en_US.UTF-8 -> en)
language_code=$(echo $LANG | cut -d'_' -f1)
LANG="${language_code:-cn}" # 默认为中文
                            # Default to Chinese

# 支持的语言列表
# List of supported languages
SUPPORTED_LANGS=("en" "cn")

# 检查语言是否支持
# Check if the language is supported
is_supported=false
for lang in "${SUPPORTED_LANGS[@]}"; do
    if [ "$LANG" = "$lang" ]; then
        is_supported=true
        break
    fi
done

if [ "$is_supported" = false ]; then
    LANG="cn" # 如果不支持，回退到中文
              # Fallback to Chinese if not supported
fi

# 文本翻译
# Text translation
TEXT_HELP_USAGE_cn="使用方法: $0 [选项]"
TEXT_HELP_USAGE_en="Usage: $0 [options]"

TEXT_HELP_OPTIONS_cn="选项:"
TEXT_HELP_OPTIONS_en="Options:"

TEXT_HELP_VERSION_cn="    -v, --version VERSION       指定版本号 (默认: latest)"
TEXT_HELP_VERSION_en="    -v, --version VERSION       Specify version number (default: latest)"

TEXT_HELP_PUSH_cn="    -p, --push                  构建并推送镜像到仓库"
TEXT_HELP_PUSH_en="    -p, --push                  Build and push image to repository"

TEXT_HELP_LOAD_cn="    -l, --load                  构建并加载到本地 Docker"
TEXT_HELP_LOAD_en="    -l, --load                  Build and load into local Docker"

TEXT_HELP_NO_CACHE_cn="    --no-cache                  不使用缓存构建"
TEXT_HELP_NO_CACHE_en="    --no-cache                  Do not use cache for building"

TEXT_HELP_PLATFORMS_cn="    --platforms PLATFORMS       指定目标平台 (默认: linux/amd64,linux/arm64,linux/arm/v7)"
TEXT_HELP_PLATFORMS_en="    --platforms PLATFORMS       Specify target platforms (default: linux/amd64,linux/arm64,linux/arm/v7)"

TEXT_HELP_LANG_cn="    --lang LANG                 设置语言 (en, cn, 默认: cn)"
TEXT_HELP_LANG_en="    --lang LANG                 Set language (en, cn, default: cn)"

TEXT_HELP_HELP_cn="    -h, --help                  显示此帮助信息"
TEXT_HELP_HELP_en="    -h, --help                  Show this help message"

TEXT_HELP_ENV_VARS_cn="环境变量:"
TEXT_HELP_ENV_VARS_en="Environment variables:"

TEXT_HELP_ENV_VERSION_cn="    VERSION                     镜像版本号"
TEXT_HELP_ENV_VERSION_en="    VERSION                     Image version number"

TEXT_HELP_ENV_DOCKERHUB_USERNAME_cn="    DOCKERHUB_USERNAME          Docker Hub 用户名"
TEXT_HELP_ENV_DOCKERHUB_USERNAME_en="    DOCKERHUB_USERNAME          Docker Hub username"

TEXT_HELP_ENV_DOCKERHUB_TOKEN_cn="    DOCKERHUB_TOKEN             Docker Hub 访问令牌"
TEXT_HELP_ENV_DOCKERHUB_TOKEN_en="    DOCKERHUB_TOKEN             Docker Hub access token"

TEXT_HELP_EXAMPLES_cn="示例:"
TEXT_HELP_EXAMPLES_en="Examples:"

TEXT_HELP_EXAMPLE_LOCAL_cn="    # 本地构建 (不推送)"
TEXT_HELP_EXAMPLE_LOCAL_en="    # Local build (no push)"

TEXT_HELP_EXAMPLE_PUSH_cn="    # 构建并推送到 Docker Hub"
TEXT_HELP_EXAMPLE_PUSH_en="    # Build and push to Docker Hub"

TEXT_HELP_EXAMPLE_PLATFORMS_cn="    # 构建特定平台"
TEXT_HELP_EXAMPLE_PLATFORMS_en="    # Build for specific platforms"

TEXT_HELP_EXAMPLE_NO_CACHE_cn="    # 不使用缓存构建"
TEXT_HELP_EXAMPLE_NO_CACHE_en="    # Build without cache"

TEXT_UNKNOWN_OPTION_cn="未知选项"
TEXT_UNKNOWN_OPTION_en="Unknown option"

TEXT_CHECKING_DEPS_cn="检查依赖..."
TEXT_CHECKING_DEPS_en="Checking dependencies..."

TEXT_DOCKER_NOT_INSTALLED_cn="Docker 未安装，请先安装 Docker"
TEXT_DOCKER_NOT_INSTALLED_en="Docker is not installed. Please install Docker first."

TEXT_BUILDX_NOT_INSTALLED_cn="Docker Buildx 未安装，请先安装 Docker Buildx"
TEXT_BUILDX_NOT_INSTALLED_en="Docker Buildx is not installed. Please install Docker Buildx first."

TEXT_DEPS_CHECK_COMPLETE_cn="依赖检查完成"
TEXT_DEPS_CHECK_COMPLETE_en="Dependency check complete."

TEXT_SETTING_UP_BUILDX_cn="设置 Docker Buildx 构建器..."
TEXT_SETTING_UP_BUILDX_en="Setting up Docker Buildx builder..."

TEXT_BUILDER_EXISTS_cn="构建器 multiarch-builder 已存在"
TEXT_BUILDER_EXISTS_en="Builder multiarch-builder already exists"

TEXT_CREATING_BUILDER_cn="创建新的构建器 multiarch-builder"
TEXT_CREATING_BUILDER_en="Creating new builder multiarch-builder"

TEXT_BUILDER_SETUP_COMPLETE_cn="构建器设置完成"
TEXT_BUILDER_SETUP_COMPLETE_en="Builder setup complete."

TEXT_LOGGING_IN_cn="登录 Docker Hub..."
TEXT_LOGGING_IN_en="Logging in to Docker Hub..."

TEXT_LOGIN_SUCCESS_cn="Docker Hub 登录成功"
TEXT_LOGIN_SUCCESS_en="Docker Hub login successful"

TEXT_DOCKERHUB_TOKEN_NOT_SET_cn="未设置 DOCKERHUB_TOKEN 环境变量"
TEXT_DOCKERHUB_TOKEN_NOT_SET_en="DOCKERHUB_TOKEN environment variable not set"

TEXT_DOCKERHUB_TOKEN_HELP_cn="请设置 DOCKERHUB_TOKEN 或手动登录: docker login"
TEXT_DOCKERHUB_TOKEN_HELP_en="Please set DOCKERHUB_TOKEN or log in manually: docker login"

TEXT_BUILDING_IMAGE_cn="开始构建镜像..."
TEXT_BUILDING_IMAGE_en="Starting image build..."

TEXT_VERSION_cn="版本"
TEXT_VERSION_en="Version"

TEXT_PLATFORMS_cn="平台"
TEXT_PLATFORMS_en="Platforms"

TEXT_EXECUTING_COMMAND_cn="执行命令"
TEXT_EXECUTING_COMMAND_en="Executing command"

TEXT_IMAGE_BUILD_COMPLETE_cn="镜像构建完成"
TEXT_IMAGE_BUILD_COMPLETE_en="Image build complete"

TEXT_BUILD_INFO_cn="构建信息"
TEXT_BUILD_INFO_en="Build Information"

TEXT_PROJECT_NAME_cn="项目名称"
TEXT_PROJECT_NAME_en="Project Name"

TEXT_PUSH_IMAGE_cn="推送镜像"
TEXT_PUSH_IMAGE_en="Push Image"

TEXT_USE_CACHE_cn="使用缓存"
TEXT_USE_CACHE_en="Use Cache"

TEXT_PUSH_TARGET_cn="推送目标"
TEXT_PUSH_TARGET_en="Push Target"

TEXT_BUILD_PROCESS_COMPLETE_cn="构建流程完成！"
TEXT_BUILD_PROCESS_COMPLETE_en="Build process complete!"

TEXT_IMAGE_PUSHED_cn="镜像已推送到 Docker Hub:"
TEXT_IMAGE_PUSHED_en="Image pushed to Docker Hub:"

TEXT_PULL_IMAGE_cn="拉取镜像:"
TEXT_PULL_IMAGE_en="Pull the image:"

# 获取翻译文本
# Get translated text
# $1: 文本ID
# $1: Text ID
get_text() {
    local text_id=$1
    local var_name="TEXT_${text_id}_${LANG}"
    local fallback_var_name="TEXT_${text_id}_en"

    if [ -n "${!var_name}" ]; then
        echo "${!var_name}"
    else
        echo "${!fallback_var_name}"
    fi
}


# ==========================================
# 函数定义
# Function Definitions
# ==========================================

# 显示帮助信息
# Show help message
show_help() {
    cat << EOF
$(get_text "HELP_USAGE")

$(get_text "HELP_OPTIONS")
$(get_text "HELP_VERSION")
$(get_text "HELP_PUSH")
$(get_text "HELP_LOAD")
$(get_text "HELP_NO_CACHE")
$(get_text "HELP_PLATFORMS")
$(get_text "HELP_LANG")
$(get_text "HELP_HELP")

$(get_text "HELP_ENV_VARS")
$(get_text "HELP_ENV_VERSION")
$(get_text "HELP_ENV_DOCKERHUB_USERNAME")
$(get_text "HELP_ENV_DOCKERHUB_TOKEN")

$(get_text "HELP_EXAMPLES")
$(get_text "HELP_EXAMPLE_LOCAL")
    $0

$(get_text "HELP_EXAMPLE_PUSH")
    $0 --push --version v1.0.0

$(get_text "HELP_EXAMPLE_PLATFORMS")
    $0 --platforms linux/amd64,linux/arm64

$(get_text "HELP_EXAMPLE_NO_CACHE")
    $0 --no-cache --push

EOF
}

# 检查依赖
# Check dependencies
check_dependencies() {
    log_info "$(get_text "CHECKING_DEPS")"

    # 检查 Docker
    # Check for Docker
    if ! command -v docker &> /dev/null; then
        log_error "$(get_text "DOCKER_NOT_INSTALLED")"
        exit 1
    fi

    # 检查 Docker Buildx
    # Check for Docker Buildx
    if ! docker buildx version &> /dev/null; then
        log_error "$(get_text "BUILDX_NOT_INSTALLED")"
        exit 1
    fi

    log_success "$(get_text "DEPS_CHECK_COMPLETE")"
}

# 创建 Buildx 构建器
# Create Buildx builder
setup_buildx() {
    log_info "$(get_text "SETTING_UP_BUILDX")"

    # 检查构建器是否存在
    # Check if builder exists
    if docker buildx inspect multiarch-builder &> /dev/null; then
        log_info "$(get_text "BUILDER_EXISTS")"
    else
        log_info "$(get_text "CREATING_BUILDER")"
        docker buildx create --name multiarch-builder --driver docker-container --use
    fi

    # 使用构建器
    # Use builder
    docker buildx use multiarch-builder

    # 启动构建器
    # Start builder
    docker buildx inspect --bootstrap

    log_success "$(get_text "BUILDER_SETUP_COMPLETE")"
}

# 登录镜像仓库
# Login to image registry
login_registry() {
    log_info "$(get_text "LOGGING_IN")"

    if [ -n "$DOCKERHUB_TOKEN" ]; then
        echo "$DOCKERHUB_TOKEN" | docker login -u "$DOCKERHUB_USERNAME" --password-stdin
        log_success "$(get_text "LOGIN_SUCCESS")"
    else
        log_error "$(get_text "DOCKERHUB_TOKEN_NOT_SET")"
        log_error "$(get_text "DOCKERHUB_TOKEN_HELP")"
        exit 1
    fi
}

# 构建镜像
# Build image
build_image() {
    log_info "$(get_text "BUILDING_IMAGE")"
    log_info "$(get_text "VERSION"): $VERSION"
    log_info "$(get_text "PLATFORMS"): $PLATFORMS"

    # 构建参数
    # Build arguments
    BUILD_ARGS=(
        "buildx" "build"
        "--platform" "$PLATFORMS"
        "--file" "Dockerfile"
    )

    # 添加标签
    # Add tags
    TAGS=(
        "--tag" "${DOCKERHUB_REPO}:${VERSION}"
    )

    # 如果不是 latest 版本，同时添加 latest 标签
    # If not the latest version, add the latest tag as well
    if [ "$VERSION" != "latest" ]; then
        TAGS+=("--tag" "${DOCKERHUB_REPO}:latest")
    fi

    BUILD_ARGS+=("${TAGS[@]}")

    # 缓存选项
    # Cache options
    if [ "$CACHE" = false ]; then
        BUILD_ARGS+=("--no-cache")
    fi

    # 推送或加载
    # Push or load
    if [ "$PUSH" = true ]; then
        BUILD_ARGS+=("--push")
    elif [ "$LOAD" = true ]; then
        BUILD_ARGS+=("--load")
    fi

    # 构建上下文
    # Build context
    BUILD_ARGS+=(".")

    # 执行构建
    # Execute build
    log_info "$(get_text "EXECUTING_COMMAND"): docker ${BUILD_ARGS[*]}"
    docker "${BUILD_ARGS[@]}"

    log_success "$(get_text "IMAGE_BUILD_COMPLETE")"
}

# 显示构建信息
# Show build information
show_build_info() {
    log_info "=========================================="
    log_info "$(get_text "BUILD_INFO")"
    log_info "=========================================="
    log_info "$(get_text "PROJECT_NAME"): $PROJECT_NAME"
    log_info "$(get_text "VERSION"): $VERSION"
    log_info "$(get_text "PLATFORMS"): $PLATFORMS"
    log_info "$(get_text "PUSH_IMAGE"): $PUSH"
    log_info "$(get_text "USE_CACHE"): $CACHE"

    if [ "$PUSH" = true ]; then
        log_info "$(get_text "PUSH_TARGET"): Docker Hub (${DOCKERHUB_REPO}:${VERSION})"
    fi

    log_info "=========================================="
}

# ==========================================
# 主程序
# Main program
# ==========================================

# 解析命令行参数
# Parse command line arguments
while [[ $# -gt 0 ]]; do
    case $1 in
        -v|--version)
            VERSION="$2"
            shift 2
            ;;
        -p|--push)
            PUSH=true
            shift
            ;;
        -l|--load)
            LOAD=true
            shift
            ;;
        --no-cache)
            CACHE=false
            shift
            ;;
        --platforms)
            PLATFORMS="$2"
            shift 2
            ;;
        --lang)
            LANG="$2"
            shift 2
            ;;
        -h|--help)
            show_help
            exit 0
            ;;
        *)
            log_error "$(get_text "UNKNOWN_OPTION"): $1"
            show_help
            exit 1
            ;;
    esac
done

# 显示构建信息
# Show build information
show_build_info

# 执行构建流程
# Execute build process
check_dependencies
setup_buildx

# if [ "$PUSH" = true ]; then
#     login_registry
# fi

build_image

log_success "=========================================="
log_success "$(get_text "BUILD_PROCESS_COMPLETE")"
log_success "=========================================="

if [ "$PUSH" = true ]; then
    log_success "$(get_text "IMAGE_PUSHED")"
    log_success "  ✓ ${DOCKERHUB_REPO}:${VERSION}"
    if [ "$VERSION" != "latest" ]; then
        log_success "  ✓ ${DOCKERHUB_REPO}:latest"
    fi
    log_success ""
    log_success "$(get_text "PULL_IMAGE")"
    log_success "  docker pull ${DOCKERHUB_REPO}:${VERSION}"
fi

