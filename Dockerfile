# 1. 使用 Go 官方镜像作为构建环境
FROM golang:1.25.1 AS builder

# 设置国内代理，解决网络访问问题
ENV GOPROXY=https://goproxy.io,direct
WORKDIR /app

# 把 go.mod 和 go.sum 复制进去（先复制依赖文件）
COPY go.mod go.sum ./
RUN go mod download

# 再复制项目源码
COPY . .

# 编译 Go 应用（确保静态编译）
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o seckill main.go

# 2. 使用 Alpine 镜像运行（而不是 Debian）
FROM alpine:latest

# 安装 CA 证书（某些 HTTPS 连接可能需要）
RUN apk --no-cache add ca-certificates

WORKDIR /app

# 从构建阶段复制二进制文件
COPY --from=builder /app/seckill .

# 复制配置文件
COPY config.yaml ./config.yaml

# 容器启动时运行这个二进制文件
CMD ["./seckill"]