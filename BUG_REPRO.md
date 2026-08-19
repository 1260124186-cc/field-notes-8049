# 修复前故障复现（Docker）

## 项目与标准命令
项目为 Field Notes HTTP 服务，标准构建命令为 `go build ./...`，取消传播回归命令为 `go test ./internal/service -run TestCanceledQueueStopsBeforeReading -count=1`。

## 环境构建与编译
当前机器为 darwin/arm64；容器使用 `golang:1.26.2`，镜像内 `go build ./...` 可以完成。Bug 基线的取消测试会失败。

## 故障触发步骤
创建一个已经取消的请求 context，再发起复核队列查询。

## 实际错误输出
`cancel error = <nil>`。

## 期望行为
请求取消后查询应立即停止，并向上层返回 `context.Canceled`。
