package notify

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

func SendingFeishuAlert(webhookURL string, msgs []string) {
	if len(msgs) == 0 {
		return
	}
	textContent := "发现Pod异常\n"
	for _, msg := range msgs {
		textContent += msg + "\n"
	}
	payload := map[string]interface{}{
		"msg_type": "text",
		"content": map[string]interface{}{
			"text": textContent,
		},
	}
	jsonData, _ := json.Marshal(payload)
	//发送请求
	resp, err := http.Post(webhookURL, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		fmt.Printf("发送告警失败: %v\n", err)
		return
	}
	defer resp.Body.Close()

	fmt.Println("已发送飞书告警!")
}
