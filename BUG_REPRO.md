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

创建包含可选步骤的运行，只完成全部必填步骤并发布报告；随后执行：

```bash
GOCACHE="$PWD/.gocache" go test -count=1 -run TestPublishedReportDoesNotMarkOptionalStepMissing ./internal/httpapi
```

## 实际错误输出

```text
--- FAIL: TestPublishedReportDoesNotMarkOptionalStepMissing (0.00s)
    optional_step_report_regression_test.go:30: optional step appeared in missing list: []interface {}{"note"}
FAIL
FAIL    example.com/protocol-run-coordinator/internal/httpapi    0.002s
FAIL
```

## 期望行为

未填写的可选步骤不应出现在报告的缺失项中；报告只应列出尚未完成的必填步骤。
