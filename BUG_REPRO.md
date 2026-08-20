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

创建属于目标协议的进行中运行，以及属于其他协议的已取消运行；随后同时按协议和状态查询，并执行：

```bash
GOCACHE="$PWD/.gocache" go test -count=1 -run TestRunListCombinesProtocolAndStatusFilters ./internal/httpapi
```

## 实际错误输出

```text
--- FAIL: TestRunListCombinesProtocolAndStatusFilters (0.00s)
    combined_filter_diagnosis_test.go:27: combined filters returned []interface {}{... run-001 ... run-002 ...}; target active run run-001 must not match
FAIL
FAIL    example.com/protocol-run-coordinator/internal/httpapi    0.002s
FAIL
```

## 期望行为

同时提供协议和状态筛选条件时，返回结果应同时满足这两个条件，不能混入只满足其中一个条件的运行。
