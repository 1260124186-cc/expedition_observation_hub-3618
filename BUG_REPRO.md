# 修复前故障复现（Docker）

## 项目与标准命令

项目使用 Go 服务入口 `go run ./cmd/observation-hub`，标准构建命令为 `go build ./...`，故障复现命令为：

```bash
go test ./internal/transport -run 'TestDuplicateIntakeKeepsConflictStatus' -count=1
```

## 环境构建与编译

在当前 arm64 平台使用 `docker build -f benzhi.Dockerfile -t go-expedition_observation_hub__015-bug:20260823 .` 构建镜像成功；容器内执行 `go build ./...` 成功。

## 故障触发步骤

1. 启动包含初始代码的服务或在服务测试环境中执行上述定向命令。
2. 先提交一条有效的现场观测，再用同一个资料编号重复提交。
3. 观察重复提交的 HTTP 响应状态。

## 实际错误输出

```text
--- FAIL: TestDuplicateIntakeKeepsConflictStatus (0.00s)
    duplicate_intake_error_regression_test.go:18: expected duplicate intake 409, got 400: {"error":"intake request \"duplicate-ridge\": application intake \"duplicate-ridge\": intake create \"duplicate-ridge\": catalog create \"duplicate-ridge\": memory create \"duplicate-ridge\": observation already exists"}
FAIL
FAIL	example.com/expedition-observation-hub/internal/transport
FAIL
```

## 期望行为

已存在的资料编号应返回冲突状态，让现场终端停止重复上传；首次有效提交仍应正常创建观测。
