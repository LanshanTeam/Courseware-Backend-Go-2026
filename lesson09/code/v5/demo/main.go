// 本地演示。每轮使用新账号，打印状态码，不打印密码和令牌。
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"example.com/mini-forum/dto"
)

const base = "http://127.0.0.1:8080/api/v1"

var client = http.Client{Timeout: 8 * time.Second}

func call(method, path string, body any, access string, want int, out any) {
	data, err := json.Marshal(body)
	if err != nil {
		log.Fatal(err)
	}
	req, err := http.NewRequest(method, base+path, bytes.NewReader(data))
	if err != nil {
		log.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	if access != "" {
		req.Header.Set("Authorization", "Bearer "+access)
	}
	res, err := client.Do(req)
	if err != nil {
		log.Fatal(err)
	}
	defer res.Body.Close()
	b, err := io.ReadAll(res.Body)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%-6s %-36s → %d\n", method, path, res.StatusCode)
	if res.StatusCode != want {
		log.Fatalf("预期 %d，查看服务端日志", want)
	}
	if out != nil {
		var env struct{ Data json.RawMessage }
		if json.Unmarshal(b, &env) != nil || json.Unmarshal(env.Data, out) != nil {
			log.Fatal("响应格式不正确")
		}
	}
}

func register() dto.Pair {
	in := dto.Credentials{Username: fmt.Sprintf("lan_%d", time.Now().UnixNano()), Password: "demo-only-123"}
	call("POST", "/auth/signup", in, "", 201, nil)
	var pair dto.Pair
	call("POST", "/auth/login", in, "", 200, &pair)
	return pair
}

func main() {
	a := register()
	b := register()
	var post struct{ ID uint }
	call("POST", "/posts", dto.CreatePost{Title: "自习", Content: "周六九点见"}, a.Access, 201, &post)
	path := fmt.Sprintf("/posts/%d", post.ID)
	call("GET", "/posts?page=1&page_size=10", nil, "", 200, nil)
	call("GET", path, nil, "", 200, nil)
	call("DELETE", path, nil, "", 401, nil)
	call("DELETE", path, nil, b.Access, 403, nil)
	call("GET", path, nil, "", 200, nil)
	call("DELETE", path, nil, a.Access, 204, nil)
	call("GET", path, nil, "", 404, nil)
	old := dto.RefreshRequest{Token: a.Refresh}
	var next dto.Pair
	call("POST", "/auth/refresh", old, "", 200, &next)
	call("POST", "/auth/refresh", old, "", 401, nil)
	current := dto.RefreshRequest{Token: next.Refresh}
	call("POST", "/auth/logout", current, "", 204, nil)
	call("POST", "/auth/refresh", current, "", 401, nil)
}
