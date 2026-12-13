package inspector

import (
	"context"
	"fmt"
	"sync"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

const alertCooldown = 5 * time.Minute

var (
	alertCache = make(map[string]time.Time)
	cacheMutex sync.Mutex
)

// 检查是否处于冷却期内
func Alert(key string) bool {
	cacheMutex.Lock()
	defer cacheMutex.Unlock()
	now := time.Now()
	for k, lastTime := range alertCache {
		if now.Sub(lastTime) > alertCooldown {
			delete(alertCache, k)
		}
	}
	if lastTime, exists := alertCache[key]; exists {
		if now.Sub(lastTime) < alertCooldown {
			return true
		}
	}
	alertCache[key] = now
	return false
}
func GetAbnormalPods(configPath string, namespace string, restartThreshold int) []string {
	// 1. 加载配置：in-cluster 失败就 fallback 到 kubeconfig
	var config *rest.Config
	var err error

	config, err = rest.InClusterConfig()
	if err != nil {
		config, err = clientcmd.BuildConfigFromFlags("", configPath)
		if err != nil {
			fmt.Printf("加载配置失败: %v\n", err)
			return nil
		}
		fmt.Println(" kubeconfig 加载成功")
	} else {
		fmt.Println(" in-cluster 配置加载成功")
	}

	// 2. 创建客户端
	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		fmt.Printf("创建 clientset 失败: %v\n", err)
		return nil
	}

	// 3. 调用 API 获取 Pod 列表
	pods, err := clientset.CoreV1().Pods(namespace).List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		fmt.Printf("获取 pod 列表失败: %v\n", err)
		return nil
	}

	fmt.Printf("连接集群成功，当前集群共有 %d 个 pod，开始检查异常...\n\n", len(pods.Items))

	var abnormalMsgs []string
	for _, pod := range pods.Items {
		// ---- 异常类型 1：状态不是 Running/Succeeded ----
		if pod.Status.Phase != "Running" && pod.Status.Phase != "Succeeded" {
			reason := string(pod.Status.Phase)
			if len(pod.Status.ContainerStatuses) > 0 && pod.Status.ContainerStatuses[0].State.Waiting != nil {
				reason = pod.Status.ContainerStatuses[0].State.Waiting.Reason
			}
			msg := fmt.Sprintf("  异常pod: %s | 命名空间: %s | 原因: %s", pod.Name, pod.Namespace, reason)
			fmt.Println(msg)
			abnormalMsgs = append(abnormalMsgs, msg)
			continue // 状态都异常了，不用再查重启次数
		}

		// ---- 异常类型 2：Running 但重启次数过多 ----
		totalRestarts := int32(0)
		for _, cs := range pod.Status.ContainerStatuses {
			totalRestarts += cs.RestartCount
		}
		if totalRestarts >= int32(restartThreshold) {
			msg := fmt.Sprintf("  重启频繁 | Pod: %s | NS: %s | 重启次数: %d", pod.Name, pod.Namespace, totalRestarts)
			fmt.Println(msg)
			abnormalMsgs = append(abnormalMsgs, msg)
		}
	}

	if len(abnormalMsgs) == 0 {
		fmt.Println(" 没有发现异常Pod")
	}

	return abnormalMsgs
}
