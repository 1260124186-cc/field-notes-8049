# Field Notes

Field Notes 是面向野外观测团队的本地 HTTP 服务。它保存观测、样本和复核信息，适合在网络不稳定的环境中运行。

## 目录

`cmd/server` 启动 HTTP 服务；`internal/model` 定义实体；`internal/repository` 提供内存存储；`internal/service` 编排业务规则；`internal/transport` 暴露 HTTP API；其余包负责配置、编码、指标和审计。

## 运行

```bash
go run ./cmd/server
```

默认监听 `127.0.0.1:18080`，可用 `FIELD_NOTES_ADDR` 覆盖。

## API

`POST /observations` 创建观测，`POST /observations/{id}/specimens` 登记样本，`GET /reviews/queue` 获取待复核队列，`POST /observations/{id}/review` 提交复核，`GET /healthz` 返回健康状态。

## 验证

```bash
go build ./...
go test ./...
```
