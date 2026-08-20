# Bug 复现说明

## 项目与标准命令

Protocol Run Coordinator 用于协调科研团队的实验协议运行。项目的常规检查命令为：

```bash
go build ./...
go test ./...
```

## 环境构建与编译

已在 Docker 中基于项目随附的 `benzhi.Dockerfile` 完成镜像构建，并在容器内执行：

```bash
go build ./...
```

编译成功。

## 故障触发步骤

在同一容器内执行：

```bash
GOCACHE="$PWD/.gocache" go test -count=1 -run TestRunListFiltersByParticipantActor ./internal/httpapi
```

## 实际错误输出

```text
--- FAIL: TestRunListFiltersByParticipantActor (0.00s)
    participant_filter_regression_test.go:28: participant filter returned []interface {}{}, want only run-001
FAIL
FAIL    example.com/protocol-run-coordinator/internal/httpapi    0.002s
FAIL
```

## 期望行为

当运行已关联该实验成员时，按成员姓名筛选应返回该运行；不带参与者条件的列表结果及协议、状态筛选行为不应受影响。
