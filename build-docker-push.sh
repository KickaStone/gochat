#!/bin/bash

# 设置错误时退出
set -e

echo "=== GoChat Backend Build and Push Script ==="

# 检查Docker是否安装
if ! command -v docker &> /dev/null; then
    echo "Error: Docker is not installed or not in PATH"
    exit 1
fi

# 配置变量
REGISTRY="push.nexus3.kksk.dev"
IMAGE_NAME="gochat/backend"
VERSION=${1:-latest}
FULL_IMAGE_NAME="${REGISTRY}/${IMAGE_NAME}:${VERSION}"

# 检查是否登录到私有Registry
check_registry_login() {
    echo "Checking login status for $REGISTRY..."

    if docker info 2>/dev/null | grep -q "$REGISTRY"; then
        echo "✓ Found $REGISTRY in docker info"
        return 0
    fi

    if [ -f ~/.docker/config.json ]; then
        if grep -q "$REGISTRY" ~/.docker/config.json 2>/dev/null; then
            echo "✓ Found $REGISTRY in docker config"
            return 0
        fi
    fi
    
    # 如果所有方法都失败，显示错误信息
    echo "Error: Not logged in to $REGISTRY"
    echo "Please run: ./docker-login.sh pusher"
    echo ""
    echo "Current docker info:"
    docker info 2>/dev/null | grep -A5 -B5 "Registries" || echo "No registry info found"
    exit 1
}

# 函数：显示帮助信息
show_help() {
    echo "Usage: $0 [VERSION]"
    echo ""
    echo "Arguments:"
    echo "  VERSION    Version tag for the image (default: latest)"
    echo ""
    echo "Examples:"
    echo "  $0           # Build and push with 'latest' tag"
    echo "  $0 v1.0.0    # Build and push with 'v1.0.0' tag"
    echo "  $0 2024.1.1  # Build and push with '2024.1.1' tag"
}

# 函数：构建镜像
build_image() {
    echo "Building Docker image: $FULL_IMAGE_NAME"
    docker build -t "$FULL_IMAGE_NAME" .
    
    # 同时打上 latest 标签（如果版本不是 latest）
    if [ "$VERSION" != "latest" ]; then
        echo "Tagging as latest: ${REGISTRY}/${IMAGE_NAME}:latest"
        docker tag "$FULL_IMAGE_NAME" "${REGISTRY}/${IMAGE_NAME}:latest"
    fi
}

# 函数：推送镜像
push_image() {
    echo "Pushing Docker image: $FULL_IMAGE_NAME"
    docker push "$FULL_IMAGE_NAME"
    
    # 推送 latest 标签（如果版本不是 latest）
    if [ "$VERSION" != "latest" ]; then
        echo "Pushing latest tag: ${REGISTRY}/${IMAGE_NAME}:latest"
        docker push "${REGISTRY}/${IMAGE_NAME}:latest"
    fi
}

# 函数：清理本地镜像
cleanup_local_images() {
    echo "Cleaning up local images..."
    docker rmi "$FULL_IMAGE_NAME" 2>/dev/null || true
    if [ "$VERSION" != "latest" ]; then
        docker rmi "${REGISTRY}/${IMAGE_NAME}:latest" 2>/dev/null || true
    fi
}

# 主逻辑
if [ "$1" = "help" ] || [ "$1" = "-h" ] || [ "$1" = "--help" ]; then
    show_help
    exit 0
fi

echo "Building and pushing version: $VERSION"
echo "Full image name: $FULL_IMAGE_NAME"
echo ""

# 检查登录状态
check_registry_login

# 构建镜像
build_image

# 推送镜像
push_image

# 清理本地镜像（可选）
read -p "Do you want to clean up local images? (y/n): " -n 1 -r
echo
if [[ $REPLY =~ ^[Yy]$ ]]; then
    cleanup_local_images
fi

echo ""
echo "=== Build and Push Completed Successfully ==="
echo "Image: $FULL_IMAGE_NAME"
echo "Registry: $REGISTRY"
echo ""
echo "You can now deploy using:"
echo "  docker-compose -f docker-compose.prod.yml up -d" 