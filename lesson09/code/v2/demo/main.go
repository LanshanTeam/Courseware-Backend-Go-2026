// 课堂演示用的客户端，独立于论坛服务。只向本机发送虚构账号。
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

func main() {
	const url = "http://127.0.0.1:8080/api/v1/auth/signup"
	client := http.Client{Timeout: 5 * time.Second}
	// 每轮生成新名字，第二个请求故意重复第一个名字。
	name := fmt.Sprintf("lan_%d", time.Now().UnixNano())
	for _, step := range []struct {
		title, user string
		want        int
	}{
		{"注册新用户", name, 201}, {"重复注册", name, 409}, {"用户名过短", "ab", 400},
	} {
		body, _ := json.Marshal(map[string]string{"username": step.user, "password": "demo-only-123"})
		fmt.Printf("\n%s  POST %s\n%s\n", step.title, url, body)
		resp, err := client.Post(url, "application/json", bytes.NewReader(body))
		if err != nil {
			log.Fatal(err)
		}
		data, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("← %s\n%s\n", resp.Status, data)
		if resp.StatusCode != step.want {
			log.Fatalf("预期状态码 %d，请检查服务和数据库", step.want)
		}
	}
}
