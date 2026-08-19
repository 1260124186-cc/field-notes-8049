# 修复前故障复现（Docker）

## 项目与标准命令
项目为 Field Notes HTTP 服务，标准构建命令为 `go build ./...`，并发回归命令为 `go test -race ./internal/service -run TestConcurrentObservationSubmissionsRemainDistinct -count=1`。

## 环境构建与编译
当前机器为 darwin/arm64；容器使用 `golang:1.26.2`，镜像内 `go build ./...` 可以完成。Bug 基线的定向测试会因并发竞争失败。

## 故障触发步骤
启动服务后，让 32 个观测员同时提交内容相同的观测记录。

## 实际错误输出
`WARNING: DATA RACE`，随后测试失败并可能出现 `fatal error: concurrent map writes`。

## 期望行为
每条提交都应得到唯一观测编号，队列和事件记录完整保留，且无数据竞争。
