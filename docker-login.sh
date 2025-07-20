#!/bin/bash

# Docker Registry 登录脚本
echo "=== Docker Registry Login Script ==="

# 配置变量
REGISTRY="nexus3.kksk.dev"
PULL_REGISTRY="${REGISTRY}"
PUSH_REGISTRY="push.${REGISTRY}"

# 显示帮助信息
show_help() {
    echo "Usage: $0 [ROLE]"
    echo ""
    echo "Roles:"
    echo "  puller    Login as puller (read-only access)"
    echo "  pusher    Login as pusher (read-write access)"
    echo "  both      Login as both roles"
    echo "  help      Show this help message"
    echo ""
    echo "Examples:"
    echo "  $0 puller    # Login as puller only"
    echo "  $0 pusher    # Login as pusher only"
    echo "  $0 both      # Login as both roles"
    echo "  $0           # Interactive mode"
}

# 检查是否已经登录到指定 Registry
check_login() {
    local registry=$1
    if docker info | grep -q "$registry"; then
        return 0
    else
        return 1
    fi
}

# 登录到指定 Registry
login_to_registry() {
    local registry=$1
    local role=$2
    
    echo ""
    echo "=== Logging in to $registry as $role ==="
    
    # 检查是否已经登录
    if check_login "$registry"; then
        echo "Already logged in to $registry"
        return 0
    fi
    
    echo "Please enter your credentials for $registry ($role role):"
    read -p "Username: " USERNAME
    read -s -p "Password: " PASSWORD
    echo
    
    # 登录到 Registry
    echo "Logging in to $registry..."
    echo "$PASSWORD" | docker login "$registry" -u "$USERNAME" --password-stdin
    
    if [ $? -eq 0 ]; then
        echo "Successfully logged in to $registry as $role"
        return 0
    else
        echo "Failed to log in to $registry"
        return 1
    fi
}

# 登录为 puller 角色
login_puller() {
    login_to_registry "$PULL_REGISTRY" "puller"
}

# 登录为 pusher 角色
login_pusher() {
    login_to_registry "$PUSH_REGISTRY" "pusher"
}

# 登录为两个角色
login_both() {
    local puller_success=false
    local pusher_success=false
    
    echo "Logging in as both puller and pusher roles..."
    
    # 登录 puller
    if login_puller; then
        puller_success=true
    fi
    
    # 登录 pusher
    if login_pusher; then
        pusher_success=true
    fi
    
    # 显示结果
    echo ""
    echo "=== Login Results ==="
    if [ "$puller_success" = true ]; then
        echo "✓ Puller login successful"
    else
        echo "✗ Puller login failed"
    fi
    
    if [ "$pusher_success" = true ]; then
        echo "✓ Pusher login successful"
    else
        echo "✗ Pusher login failed"
    fi
    
    # 如果都失败了，退出
    if [ "$puller_success" = false ] && [ "$pusher_success" = false ]; then
        echo "All login attempts failed"
        exit 1
    fi
}

# 交互式模式
interactive_mode() {
    echo "Please select your role:"
    echo "1) Puller (read-only access)"
    echo "2) Pusher (read-write access)"
    echo "3) Both roles"
    echo "4) Exit"
    
    read -p "Enter your choice (1-4): " choice
    
    case $choice in
        1)
            login_puller
            ;;
        2)
            login_pusher
            ;;
        3)
            login_both
            ;;
        4)
            echo "Exiting..."
            exit 0
            ;;
        *)
            echo "Invalid choice. Please try again."
            interactive_mode
            ;;
    esac
}

# 显示当前登录状态
show_status() {
    echo ""
    echo "=== Current Login Status ==="
    
    if check_login "$PULL_REGISTRY"; then
        echo "✓ Logged in to $PULL_REGISTRY (puller)"
    else
        echo "✗ Not logged in to $PULL_REGISTRY (puller)"
    fi
    
    if check_login "$PUSH_REGISTRY"; then
        echo "✓ Logged in to $PUSH_REGISTRY (pusher)"
    else
        echo "✗ Not logged in to $PUSH_REGISTRY (pusher)"
    fi
}

# 主逻辑
ROLE=${1:-interactive}

case "$ROLE" in
    puller)
        login_puller
        ;;
    pusher)
        login_pusher
        ;;
    both)
        login_both
        ;;
    help|--help|-h)
        show_help
        exit 0
        ;;
    interactive|"")
        interactive_mode
        ;;
    *)
        echo "Error: Unknown role '$ROLE'"
        show_help
        exit 1
        ;;
esac

# 显示最终状态
show_status 

