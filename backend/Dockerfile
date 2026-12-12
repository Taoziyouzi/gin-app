# 构建阶段：编译 Go 程序
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /server .

# 运行阶段：只带编译好的二进制，镜像更小
FROM alpine:latest
WORKDIR /app
COPY --from=builder /server ./server
EXPOSE 8080
CMD ["./server"]
