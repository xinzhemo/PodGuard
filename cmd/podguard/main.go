package main

import (
	"fmt"
	"os"
	"strconv"

	"k8s.io/client-go/tools/clientcmd"

	"PodGuard/internal/inspector"
	"PodGuard/internal/notify"
)

func main() {
	fmt.Println("=== PodGuard 巡检工具启动 ===")

	// 判断运行环境：Pod 内用 in-cluster，本地用 kubeconfig
	var kubeconfig string
	if _, err := os.Stat("/var/run/secrets/kubernetes.io/serviceaccount/token"); err == nil {
		kubeconfig = ""
		fmt.Println("[模式] in-cluster 模式，使用 ServiceAccount 认证")
	} else {
		kubeconfig = clientcmd.RecommendedHomeFile
		fmt.Println("[模式] 本地开发模式，使用 kubeconfig")
	}

	// 读取环境变量：巡检命名空间
	namespace := os.Getenv("NAMESPACE")
	if namespace == "" {
		fmt.Println("[配置] 巡检范围：全部命名空间")
	} else {
		fmt.Printf("[配置] 巡检范围：%s 命名空间\n", namespace)
	}

	// 读取环境变量：重启次数阈值
	restartThreshold := 3
	if v := os.Getenv("RESTART_THRESHOLD"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			restartThreshold = n
		}
	}
	fmt.Printf("[配置] 重启告警阈值：%d 次\n", restartThreshold)

	fmt.Println()

	// 执行巡检
	abnormalMsgs := inspector.GetAbnormalPods(kubeconfig, namespace, restartThreshold)

	// 飞书告警
	feishuWebhook := os.Getenv("FEISHU_WEBHOOK")
	if feishuWebhook == "" {
		fmt.Println("[提示] 未配置 FEISHU_WEBHOOK，仅打印异常信息")
	}

	if len(abnormalMsgs) > 0 {
		fmt.Printf("\n  检测到 %d 个异常 Pod！\n", len(abnormalMsgs))
		notify.SendingFeishuAlert(feishuWebhook, abnormalMsgs)
	} else {
		fmt.Println("\n 没有发现异常 Pod，集群一切正常！")
	}
}
