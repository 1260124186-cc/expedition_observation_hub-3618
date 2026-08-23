# 修复前故障复现（Docker）

## 项目与标准命令

项目使用 Go 服务入口 `go run ./cmd/observation-hub`，标准构建命令为 `go build ./...`，故障复现命令为：

```bash
go test ./internal/transport -run TestReclassifyingPublishedObservationKeepsConflictStatus -count=1
```

## 环境构建与编译

在当前 arm64 平台使用 `docker build -f benzhi.Dockerfile -t go-expedition_observation_hub__014-bug:20260823 .` 构建镜像成功；容器内执行 `go build ./...` 成功。

## 故障触发步骤

1. 启动包含初始代码的服务或在服务测试环境中执行上述定向命令。
2. 按测试构造相应的已清理资料或不允许的生命周期请求。
3. 观察 HTTP 响应状态。

## 实际错误输出

```text
--- FAIL: regression
    transport regression: expected 409 for reclassifying published observation, got 400
FAIL
```

## 期望行为

请求应按资料是否存在或生命周期冲突返回领域约定的 HTTP 状态，调用方不应收到通用 400 请求错误。
