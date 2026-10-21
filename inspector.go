package main

import (
	"context"
	"fmt"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
)

func GetAbnormalPods(configPath string) []string {
	//1.加载配置
	config, err := clientcmd.BuildConfigFromFlags("", configPath)
	if err != nil {
		fmt.Printf("加载kubeconfig失败: %v\n", err)
		return nil
	}
	//2.创建客户端
	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		fmt.Printf("创建clientset失败: %v\n", err)
		return nil
	}
	//3.调用API
	pods, err := clientset.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		fmt.Printf("获取pod列表失败: %v\n", err)
		return nil
	}
	fmt.Printf("连接集群成功，当前集群共有%d个pod,开始检查异常...: \n", len(pods.Items))
	var abnormalMsgs []string
	for _, pod := range pods.Items {
		//状态正常跳过
		if pod.Status.Phase == "Running" || pod.Status.Phase == "Succeeded" {
			continue
		}
		//状态异常开始查找原因
		reason := string(pod.Status.Phase)
		if len(pod.Status.ContainerStatuses) > 0 && pod.Status.ContainerStatuses[0].State.Waiting != nil {
			reason = pod.Status.ContainerStatuses[0].State.Waiting.Reason
		}
		//拼装告警信息
		msg := fmt.Sprintf("异常pod: %s | 命名空间 : %s | 原因:  %s", pod.Name, pod.Namespace, reason)
		fmt.Printf(msg)
		abnormalMsgs = append(abnormalMsgs, msg)
	}
	if len(abnormalMsgs) == 0 {
		fmt.Println("没有发现异常Pod")
	}
	return abnormalMsgs
}
