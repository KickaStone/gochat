#!/bin/bash

# 设置错误时退出
set -e

echo "=== GoChat Backend Build Script ==="

# 检查必要的工具
check_tools() {
    echo "Checking required tools..."
    
    # 检查go
    if ! command -v go &> /dev/null; then
        echo "Error: Go is not installed or not in PATH"
        exit 1
    fi
    
    # 检查gofmt
    if ! command -v gofmt &> /dev/null; then
        echo "Error: gofmt is not installed or not in PATH"
        exit 1
    fi
    
    # 检查goimports
    if ! command -v goimports &> /dev/null; then
        echo "Warning: goimports is not installed, installing..."
        go install golang.org/x/tools/cmd/goimports@latest
    fi
    
    # 检查golangci-lint
    if ! command -v golangci-lint &> /dev/null; then
        echo "Warning: golangci-lint is not installed, installing..."
        go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
    fi
    
    echo "All tools are available."
}

# 执行工具检查
check_tools

# 1. 依赖管理 - 首先整理和验证依赖
echo 
echo "1. Managing dependencies..."
echo "Running go mod tidy..."
go mod tidy

echo "Running go mod verify..."
go mod verify

# 2. 代码格式化 - 在检查之前格式化代码
echo 
echo "2. Formatting code..."
echo "Running gofmt..."
gofmt -w .

echo "Running goimports..."
goimports -w .

# 3. 静态代码检查 - 在构建之前检查代码质量
echo 
echo "3. Static code analysis..."
echo "Running go vet..."
go vet ./...

echo "Running golangci-lint..."
golangci-lint run

# 4. 构建应用 - 构建可执行文件
echo 
echo "4. Building application..."
echo "Running go build..."
go build -o ./bin/gochat-backend ./cmd/main.go

# 5. 运行测试 - 构建成功后运行测试
echo "5. Running tests..."
echo "Running go test..."
go test -v ./...

echo "=== Build completed successfully! ==="
echo "Executable: ./bin/gochat-backend"