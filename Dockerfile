# 构建阶段
FROM nexus3.kksk.dev/golang:1.24.4-alpine AS builder

# 设置工作目录
WORKDIR /app

# 配置 Alpine 镜像源为多个国内源，提供备选方案
RUN echo "https://mirrors.aliyun.com/alpine/v3.22/main" > /etc/apk/repositories && \
    echo "https://mirrors.aliyun.com/alpine/v3.22/community" >> /etc/apk/repositories && \
    echo "https://mirrors.tuna.tsinghua.edu.cn/alpine/v3.22/main" >> /etc/apk/repositories && \
    echo "https://mirrors.tuna.tsinghua.edu.cn/alpine/v3.22/community" >> /etc/apk/repositories

# 更新包索引并安装必要的系统依赖
RUN apk update && apk add --no-cache git ca-certificates tzdata

# 设置go代理
RUN go env -w GOPROXY=https://goproxy.cn,direct

# 复制go mod文件
COPY go.mod go.sum ./

# 下载依赖
RUN go mod download

# 复制源代码
COPY . .

# 构建应用
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o gochat-backend ./cmd/main.go

# 运行阶段
FROM nexus3.kksk.dev/alpine:latest

# 配置 Alpine 镜像源为多个国内源
RUN echo "https://mirrors.aliyun.com/alpine/v3.22/main" > /etc/apk/repositories && \
    echo "https://mirrors.aliyun.com/alpine/v3.22/community" >> /etc/apk/repositories && \
    echo "https://mirrors.tuna.tsinghua.edu.cn/alpine/v3.22/main" >> /etc/apk/repositories && \
    echo "https://mirrors.tuna.tsinghua.edu.cn/alpine/v3.22/community" >> /etc/apk/repositories

# 更新包索引并安装必要的运行时依赖
RUN apk update && apk --no-cache add ca-certificates tzdata

# 创建非root用户
RUN addgroup -g 1001 -S gochat && \
    adduser -u 1001 -S gochat -G gochat

# 设置工作目录
WORKDIR /app

# 从构建阶段复制二进制文件
COPY --from=builder /app/gochat-backend .

# 创建必要的目录
RUN mkdir -p /app/logs /app/static/avatars /app/static/files && \
    chown -R gochat:gochat /app

# 切换到非root用户
USER gochat

# 暴露端口
EXPOSE 8080

# 健康检查
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/ || exit 1

# 启动应用
CMD ["./gochat-backend"] 