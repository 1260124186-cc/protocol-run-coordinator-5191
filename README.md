# Protocol Run Coordinator

Protocol Run Coordinator 帮助科研团队登记实验协议、协调一次运行中的步骤观测，并在所有必填步骤完成后发布审阅报告。它服务于研究协调员、实验成员和审阅员，不依赖外部服务。

## 运行

```bash
go run ./cmd/server
curl http://127.0.0.1:18085/healthz
```

服务默认监听 `127.0.0.1:18085`，可用 `PROTOCOL_ADDR` 覆盖。

## 验证

```bash
go build ./...
go test ./...
```

## HTTP API

### 协议

- `POST /protocols` 创建协议。
- `POST /protocols/from-template` 基于模板登记协议，可携带步骤校验规则。
- `GET /templates` 列出可用协议模板。
- `GET /protocols` 列出全部协议摘要。
- `GET /protocols/{id}` 查询协议详情。
- `GET /protocols/{id}/summary` 协议摘要，含步骤与关联运行统计。
- `PUT /protocols/{id}` 修订协议目标与步骤。

### 运行与观测

- `POST /protocols/{id}/runs` 启动运行。
- `GET /runs` 列出运行概览，支持 `protocol_id`、`status`、`participant` 过滤。
- `GET /runs/{id}` 查询运行进度与观测。
- `POST /runs/{id}/observations` 记录步骤观测，返回完成度与质量评估。
- `POST /runs/{id}/observations/batch` 批量导入观测。
- `POST /runs/{id}/participants` 加入运行参与者并记录阶段事件。
- `POST /runs/{id}/cancel` 取消运行。
- `GET /runs/{id}/timeline` 运行时间线，按时间排列事件节点。
- `GET /runs/{id}/report` 运行报告详情，含每步观测与汇总指标。

### 审阅与审计

- `POST /runs/{id}/review` 审阅并发布报告。
- `POST /runs/{id}/comments` 追加审阅意见到历史。
- `GET /runs/{id}/comments` 查询审阅意见历史。
- `GET /runs/{id}/audit` 单次运行的审计事件日志。
- `GET /audit/events` 全局审计事件日志。

### 演示

- `POST /demo/create`、`POST /demo/start`、`POST /demo/observe`、`POST /demo/review` 串联完整流程。

## 目录

- `cmd/server`：HTTP 服务入口与默认配置。
- `internal/model`：协议、运行、观测与审阅的领域模型及校验。
- `internal/protocol`：协议与步骤规则、模板与摘要描述。
- `internal/run`：运行状态、观测记录、质量评估与进度计算。
- `internal/quality`：观测质量阈值规则、批量评估与异常标记。
- `internal/review`：完整性审阅、报告渲染与结构化报告详情。
- `internal/summary`：协议摘要与运行概览查询。
- `internal/timeline`：运行时间线构建。
- `internal/audit`：审计事件查询与日志组装。
- `internal/httpapi`：JSON API、错误映射、查询 handler 与演示请求。
- `internal/store`：进程内持久化与事件记录。
