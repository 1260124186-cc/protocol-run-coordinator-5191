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

在同一容器内先为某一步记录越界观测，再将该步骤更正为合格观测；随后执行：

```bash
GOCACHE="$PWD/.gocache" go test -count=1 -run TestCorrectedObservationClearsPublishedAnomalyState ./internal/httpapi
```

## 实际错误输出

```text
--- FAIL: TestCorrectedObservationClearsPublishedAnomalyState (0.00s)
    observation_correction_regression_test.go:23: corrected observation still has quality errors: map[string]interface {}{... "flag":"above_max", ... "value":99 ...}
FAIL
FAIL    example.com/protocol-run-coordinator/internal/httpapi    0.002s
FAIL
```

## 期望行为

更正同一步的观测后，质量评估和已发布的异常状态应反映当前合格值，不能继续保留更正前越界值产生的错误。
