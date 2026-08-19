# 修复前故障复现（Docker）

## 项目与标准命令
项目为 Field Notes HTTP 服务，标准构建命令为 `go build ./...`，标签隔离回归命令为 `go test ./internal/service -run TestObservationReadsDoNotShareTagStorage -count=1`。

## 环境构建与编译
当前机器为 darwin/arm64；容器使用 `golang:1.26.2`，镜像内 `go build ./...` 可以完成。Bug 基线的读取隔离测试会失败。

## 故障触发步骤
读取观测后只在调用方修改返回对象的第一个标签，再次读取同一观测。

## 实际错误输出
`stored tag was mutated: "changed-by-reader"`。

## 期望行为
调用方修改读取结果不应改变服务内保存的原始标签。
