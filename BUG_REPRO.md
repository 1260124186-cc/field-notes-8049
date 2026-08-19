# 修复前故障复现（Docker）

## 项目与标准命令
项目为 Field Notes HTTP 服务，标准构建命令为 `go build ./...`，错误链回归命令为 `go test ./internal/service -run TestMissingObservationPreservesSentinel -count=1`。

## 环境构建与编译
当前机器为 darwin/arm64；容器使用 `golang:1.26.2`，镜像内 `go build ./...` 可以完成。Bug 基线的错误链测试会失败。

## 故障触发步骤
分别查询不存在的观测，并尝试为该编号登记样本、提交复核。

## 实际错误输出
`errors.Is 无法识别 not found`，测试报告 `get error lost sentinel`。

## 期望行为
三类操作都应保留可由调用方识别的“记录不存在”错误。
