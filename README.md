# 摄影棚设备验收预检与可用性建档平台

系统围绕采购批次到场后的技术验收，而非库存采购。Go 服务提供 CSV/粘贴行预检、规范化序列号去重、关键检查、复验与可用性决策、幂等批次确认、设备履历和可验证报告摘要；Vue 控制台包含预检向导、验收工作台、复验队列、报告和规范配置。

运行前从 `.env.example` 创建配置，启动 PostgreSQL 并执行 `migrations/001_equipment.sql`，随后运行 `go run ./cmd/server`。也可用 `docker compose up --build`。示例文件位于 `scripts/sample-import.csv`，其中同时包含有效、重复和缺字段行。API 根路径为 `/api/v1`，确认入口为 `POST /api/v1/intake/confirm`。

状态为 pending、retest、available、restricted、returned、scrapped。只有所有关键项通过才可进入 available；同批次存在任一行级错误时不写入任何设备；序列号忽略空白与大小写后唯一；相同幂等键及摘要的重试返回既有结果，不会重复建档。

本项目已执行 `go test ./...`、`go test -race ./...`、`go vet ./...`。前端验证命令为 `cd web && npm ci && npm test && npm run build`。服务提供 `/healthz`、`/readyz`，日志不会记录附件正文或序列化请求体。
