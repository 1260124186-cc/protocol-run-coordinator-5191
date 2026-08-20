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

完成全部必填观测并发布报告后，再读取同一运行的报告详情；随后执行：

```bash
GOCACHE="$PWD/.gocache" go test -count=1 -run TestReportReadKeepsPublishedReview ./internal/httpapi
```

## 实际错误输出

```text
--- FAIL: TestReportReadKeepsPublishedReview (0.00s)
    published_review_clone_diagnosis_test.go:28: published run lost report on read: {... "has_report":false, "published_at":"0001-01-01T00:00:00Z", ...}
FAIL
FAIL    example.com/protocol-run-coordinator/internal/httpapi    0.002s
FAIL
```

## 期望行为

报告发布成功后，再次读取该运行的详情应仍显示已发布报告，并保留相应的发布时间和报告内容。
