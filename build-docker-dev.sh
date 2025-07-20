#!/bin/bash

# 设置错误时退出
set -e

echo "=== GoChat Backend Docker Build Script ==="

# 检查Docker是否安装
if ! command -v docker &> /dev/null; then
    echo "Error: Docker is not installed or not in PATH"
    exit 1
fi

if ! command -v docker-compose &> /dev/null; then
    echo "Error: Docker Compose is not installed or not in PATH"
    exit 1
fi

# 检查是否登录到私有Registry
check_registry_login() {
    if ! docker info | grep -q "nexus3.kksk.dev"; then
        echo "Warning: Not logged in to nexus3.kksk.dev"
        echo "Please run: ./docker-login.sh"
        echo "Or manually login with: docker login nexus3.kksk.dev"
        read -p "Do you want to login now? (y/n): " -n 1 -r
        echo
        if [[ $REPLY =~ ^[Yy]$ ]]; then
            ./docker-login.sh
        fi
    fi
}

# 函数：显示帮助信息
show_help() {
    echo "Usage: $0 [OPTION]"
    echo ""
    echo "Options:"
    echo "  build     Build Docker images"
    echo "  up        Start all services"
    echo "  down      Stop all services"
    echo "  restart   Restart all services"
    echo "  logs      Show logs"
    echo "  dev       Start development environment"
    echo "  clean     Clean up containers and volumes"
    echo "  help      Show this help message"
    echo ""
    echo "Examples:"
    echo "  $0 build    # Build all Docker images"
    echo "  $0 up       # Start all services"
    echo "  $0 dev      # Start development environment"
}

# 函数：构建Docker镜像
build_images() {
    echo "Building Docker images..."
    check_registry_login
    docker-compose build
}

# 函数：启动服务
start_services() {
    echo "Starting services..."
    check_registry_login
    docker-compose up -d
    echo "Services started. Access:"
    echo "  - GoChat API: http://localhost:8080"
    echo "  - Kafka UI: http://localhost:8081"
}

# 函数：停止服务
stop_services() {
    echo "Stopping services..."
    docker-compose down
}

# 函数：重启服务
restart_services() {
    echo "Restarting services..."
    docker-compose restart
}

# 函数：显示日志
show_logs() {
    echo "Showing logs..."
    docker-compose logs -f
}

# 函数：开发环境
start_dev() {
    echo "Starting development environment..."
    check_registry_login
    docker-compose -f docker-compose.yml -f docker-compose.override.yml up -d
    echo "Development environment started."
    echo "  - GoChat API: http://localhost:8080"
    echo "  - Kafka UI: http://localhost:8081"
    echo "  - MySQL: localhost:3306"
    echo "  - Redis: localhost:6379"
    echo "  - Kafka: localhost:9092"
}

# 函数：清理
clean_up() {
    echo "Cleaning up containers and volumes..."
    docker-compose down -v --remove-orphans
    docker system prune -f
}

# 主逻辑
case "${1:-help}" in
    build)
        build_images
        ;;
    up)
        start_services
        ;;
    down)
        stop_services
        ;;
    restart)
        restart_services
        ;;
    logs)
        show_logs
        ;;
    dev)
        start_dev
        ;;
    clean)
        clean_up
        ;;
    help|*)
        show_help
        ;;
esac 