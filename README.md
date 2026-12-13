# PodGuard 

PodGuard 是一个基于 Go + client-go 写的轻量级 K8s 巡检工具。主要为了解决平时运维盯盘太累的问题，自动抓取 CrashLoopBackOff、镜像拉取失败这些异常，然后直接推飞书告警。

##  核心特性

*   **直接调 API**：用 client-go 和 API Server 交互，不需要在服务器上装 kubectl。
*   **异常识别**：精准解析 ContainerStatuses，能认出 6 种常见的 Pod 异常状态，正常的会自动跳过。
*   **告警降噪**：加了 TTL 缓存和 sync.Mutex 并发锁，同一个 Pod 的同类报错，短时间内只推一次，防止半夜被飞书轰炸。
*   **工程化/部署**：支持 in-cluster 和本地 kubeconfig 两种模式。带了标准的多阶段 Dockerfile 构建，以及 K8s CronJob + 最小 RBAC 权限清单。

##  怎么跑起来

### 1. 本地开发调试
```bash
go mod tidy
export FEISHU_WEBHOOK="你的飞书Token"
go run ./cmd/podguard/main.go
```
### 2. 扔到集群里跑（CronJob 定时巡检）
项目里 `manifests/` 目录下提供了 YAML，直接 apply 就行：

```bash
# 给权限 + 创建定时任务（默认 5 分钟跑一次）
kubectl apply -f manifests/podguard.yaml
```
### 故障复现与测试
制作一个假的故障测试下能否使用，可以写一个测试的pod(例如故意写错镜像)
```bash
kubectl run test-pod --image=redis:wrong-tag -n default
```
## 预期结果： Pod卡在ImagePullBackOff后，等5分钟就能收到飞书告警
![飞书告警截图](doc/feishu.png)

## 踩坑记录
 告警风暴问题：一开始没做去重，并发查的时候飞书疯狂重复推送。后来在 `internal/inspector` 里加了并发安全的 `Map` 和 `sync.Mutex`，设了 `TTL` 过期时间，才把告警压下来。
 探针误杀：之前测服务，因为 `Readiness` 探针的 `initialDelaySeconds` 设得太短，程序还没起完就被 K8s 判定死亡重启了，踩了个大坑。

## 局限性

目前未做告警历史的持久化存储（比如落库），重启就没了。
主要是在单节点集群验证的，没有接入超大规模生产环境，非生产可用级工具。