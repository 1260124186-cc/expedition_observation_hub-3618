# Expedition Observation Hub

Expedition Observation Hub 是一个离线科研考察资料服务。现场采集员提交观测，研究协调员补充分类，资料管理员发布条目，研究人员可按标签或来源检索公开目录。

## 目录结构
- `cmd/observation-hub`：HTTP 服务入口。
- `internal/domain`：观测、分类、发布状态和领域错误。
- `internal/catalog`：内存观测仓库和公开目录。
- `internal/workflow`：接收、分类、发布用例。
- `internal/transport`：HTTP 路由、请求解码和响应。
- `internal/queue`：发布事件的异步处理。
- `internal/storage`：快照与事件日志抽象。
- `internal/config`、`internal/metrics`、`internal/audit`、`internal/format`：配置、健康指标、事件记录和展示辅助。

## 运行
```bash
go run ./cmd/observation-hub
go build ./...
go test ./...
```

默认监听 `127.0.0.1:18080`，可通过 `OBSERVATION_ADDR` 修改。服务提供 `GET /healthz`、`GET /v1/observations`、`GET /v1/observations/{id}`、`POST /v1/observations`、`POST /v1/observations/{id}/classify`、`POST /v1/observations/{id}/publish` 和 `GET /v1/catalog`。
