# PodGuard 

PodGuard 是一个基于 Go + `client-go` 开发的轻量级 Kubernetes 集群巡检与飞书告警工具。旨在解决日常运维中，Pod 假死、拉取镜像失败经常等到业务报错才发现，纯靠人工盯盘效率极低的痛点。

##  核心特性

- **原生 API 接入**：直接与 K8s API Server 交互，无需依赖 `kubectl`。
- **精准异常过滤**：提取 `ContainerStatuses`，精准识别 `CrashLoopBackOff`、`ImagePullBackOff` 等深层异常原因，自动跳过正常运行的 Pod。
- **结构化告警**：集成飞书 Webhook，秒级推送包含命名空间、Pod 名称及错误原因的结构化告警卡片。
- **安全规范**：敏感 Webhook 地址通过环境变量注入，杜绝密钥硬编码泄露风险。
- **工程化交付**：提供多阶段构建的 Dockerfile，支持极小镜像打包与容器化部署。

##  技术栈

- **开发语言**：Go (1.20+)
- **核心依赖**：`k8s.io/client-go`
- **容器化**：Docker (Alpine 极小镜像)

##  快速开始

### 1. 本地运行

确保本地存在 `~/.kube/config` 文件。

```bash
# 拉取依赖
go mod tidy

# 设置飞书 Webhook 环境变量
export FEISHU_WEBHOOK="https://open.feishu.cn/open-apis/bot/v2/hook/你的真实Token"

# 运行程序
go run .