# protocol-run-coordinator__009 Docker 交付说明

## 项目概览
- Protocol Run Coordinator 帮助科研团队登记实验协议、协调一次运行中的步骤观测，并在所有必填步骤完成后发布审阅报告。它服务于研究协调员、实验成员和审阅员，不依赖外部服务。
- Go module: `example.com/protocol-run-coordinator`

## 标准命令

```bash
go build ./...
go test ./...
```

## 实际启动入口

```bash
go run ./cmd/server
```

## Docker 构建

```bash
./build_benzhi_docker.sh protocol-run-coordinator__009-benzhi linux/amd64
docker run --rm -it protocol-run-coordinator__009-benzhi bash
```

## 环境

- 基础镜像: `golang:1.26.2`
- 依赖在镜像构建阶段预下载，容器内可直接执行 Go 构建和测试命令。
- 代码目录: `/app`
- 源码中检测到的服务端口: `99`, `18085`
