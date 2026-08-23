# Expedition Observation Hub

## 项目目标
为科研考察队提供一个本地运行的观测资料服务，统一接收现场观测、补充分类信息，并把通过审核的观测发布到可查询目录中。服务只依赖内存状态，适合离线演示与自动化验证。

## 用户角色
- 现场采集员：提交带有时间、地点和测量摘要的观测。
- 研究协调员：补充分类标签、处理待审核状态。
- 资料管理员：发布已完成的观测并查询目录。

## 核心实体
- Observation：一次现场观测，包含来源、坐标、摘要和状态。
- Classification：协调员给观测补充的标签与置信度。
- Publication：资料管理员确认后产生的公开目录条目。
- JournalEntry：用于记录状态变更的内部事件。

## 业务流程
### intake-observation
- 参与角色：现场采集员
- 入口：POST /v1/observations
- 步骤：解析请求；校验标识、来源和摘要；创建待分类观测。
- 成功结果：返回 observation_id 与 pending_classification 状态。
- 失败场景：字段缺失或重复标识返回 4xx。
- 验证方式：请求后通过 GET /v1/observations/{id} 查询。

### classify-observation
- 参与角色：研究协调员
- 入口：POST /v1/observations/{id}/classify
- 步骤：读取待分类观测；校验标签和置信度；写入分类并转为 classified。
- 成功结果：返回分类后的观测摘要。
- 失败场景：未知观测、非法标签或状态不匹配返回 4xx。
- 验证方式：分类接口返回 classified 并可再次查询。

### publish-observation
- 参与角色：资料管理员
- 入口：POST /v1/observations/{id}/publish
- 步骤：确认观测已有分类；生成公开目录条目；追加发布事件。
- 成功结果：返回 published 状态和公开编号。
- 失败场景：未分类观测不能发布。
- 验证方式：发布后 GET /v1/catalog 返回公开条目。

### search-catalog
- 参与角色：研究人员
- 入口：GET /v1/catalog?label=...
- 步骤：读取公开目录；按标签和来源过滤；返回稳定排序结果。
- 成功结果：返回匹配的公开观测。
- 失败场景：未知过滤字段返回 400。
- 验证方式：先发布观测，再用标签过滤查询。

## 状态与规则
观测状态按 pending_classification -> classified -> published 单向推进；同一标识不可重复接收；分类标签为预定义的小写词；置信度必须在 0 到 1 之间；只有 classified 状态可发布。

## 接口与验证
服务监听 `OBSERVATION_ADDR`，默认 `127.0.0.1:18080`。`GET /healthz` 返回服务状态，`GET /v1/observations` 返回内部观测列表，`GET /v1/catalog` 返回公开目录。标准验证命令为 `go build ./...` 与 `go test ./...`。
