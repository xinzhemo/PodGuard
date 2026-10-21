package main

import (
	"fmt"
	"os"

	"k8s.io/client-go/tools/clientcmd"
)

func main() {
	fmt.Println("开始使用巡检工具...")
	//获得配置路径
	kubeconfig := clientcmd.RecommendedHomeFile
	//执行巡检，拿到异常列表
	abnormalMsgs := GetAbnormalPods(kubeconfig)
	//飞书地址(通过设置export FEISHU_WEBHOOK="真实链接"环境变量来进行使用)
	feishuWebhook := os.Getenv("FEISHU_WEBHOOK")
	if feishuWebhook == "" {
		feishuWebhook = ""
	}
	if len(abnormalMsgs) > 0 {
		SendingFeishuAlert(feishuWebhook, abnormalMsgs)
	}
}
