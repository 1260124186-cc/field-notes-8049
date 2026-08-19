# 修复前故障复现（Docker）

## 项目与标准命令
项目为 Field Notes HTTP 服务，标准构建命令为 `go build ./...`，首条数据回归命令为 `go test ./internal/service -run TestFreshServiceAcceptsFirstObservation -count=1`。

## 环境构建与编译
当前机器为 darwin/arm64；容器使用 `golang:1.26.2`，镜像内 `go build ./...` 可以完成。Bug 基线的首条写入测试会失败。

## 故障触发步骤
启动全新服务进程，不预先写入任何观测，然后提交第一条观测。

## 实际错误输出
`panic: assignment to entry in nil map`。

## 期望行为
空服务应接受第一条观测并将其放入待复核队列。
