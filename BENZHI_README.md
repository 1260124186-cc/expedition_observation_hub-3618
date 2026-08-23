# expedition_observation_hub__004 Docker 交付说明

## 项目概览
- Expedition Observation Hub 是一个离线科研考察资料服务。现场采集员提交观测，研究协调员补充分类，资料管理员发布条目，研究人员可按标签或来源检索公开目录。
- Go module: `example.com/expedition-observation-hub`

## 标准命令

```bash
go build ./...
go test ./...
```

## 实际启动入口

```bash
go run ./cmd/observation-hub
```

## Docker 构建

```bash
./build_benzhi_docker.sh expedition_observation_hub__004-benzhi linux/amd64
docker run --rm -it expedition_observation_hub__004-benzhi bash
```

## 环境

- 基础镜像: `golang:1.26.2`
- 依赖在镜像构建阶段预下载，容器内可直接执行 Go 构建和测试命令。
- 代码目录: `/app`
- 源码中检测到的服务端口: `12`, `18080`
