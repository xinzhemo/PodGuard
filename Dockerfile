# 第一阶段：编译环境 (Builder)
FROM docker.m.daocloud.io/library/golang:1.24-alpine AS builder
# 设置工作目录
WORKDIR /app
# 拷贝依赖文件先下载）
COPY go.mod go.sum ./
RUN go env -w GOPROXY=https://goproxy.cn,direct && go mod download
# 拷贝源码并编译成二进制
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o podguard .

# 第二阶段：运行环境 (Runner)
FROM docker.m.daocloud.io/library/alpine:latest
WORKDIR /app
# 从 builder 阶段只把编译好的二进制拷过来
COPY --from=builder /app/podguard .
# 启动命令
ENTRYPOINT ["./podguard"]