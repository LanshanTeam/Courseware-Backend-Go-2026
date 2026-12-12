package main

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"example.com/mini-forum/dao/mysql"
	"example.com/mini-forum/model"
	"example.com/mini-forum/router"
	"example.com/mini-forum/util/password"
)

func TestSignup(t *testing.T) {
	dsn := os.Getenv("FORUM_TEST_DSN")
	if dsn == "" {
		t.Skip("仅对已指定的独立演示库运行")
	}
	if err := mysql.Init(dsn); err != nil {
		t.Fatal(err)
	}
	r := router.Init()
	name := fmt.Sprintf("test_%d", time.Now().UnixNano())
	for _, tc := range []struct {
		name         string
		status, code int
	}{{name, 201, 0}, {name, 409, 10004}, {"ab", 400, 10003}} {
		req := httptest.NewRequest("POST", "/api/v1/auth/signup", strings.NewReader(fmt.Sprintf(`{"username":%q,"password":"demo-only-123"}`, tc.name)))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		var result struct {
			Code int
			Data map[string]any
		}
		if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil || w.Code != tc.status || result.Code != tc.code {
			t.Fatalf("%d %s", w.Code, w.Body.String())
		}
		if tc.status == 201 && (result.Data["username"] != name || result.Data["id"] == nil || len(result.Data) != 2) {
			t.Fatal("unexpected user fields")
		}
		if tc.status != 201 && result.Data != nil {
			t.Fatal("expected null data")
		}
	}
	var users []model.User
	if err := mysql.DB.Where("username = ?", name).Find(&users).Error; err != nil || len(users) != 1 {
		t.Fatal("expected one user")
	}
	if password.Compare(users[0].PasswordHash, "demo-only-123") != nil {
		t.Fatal("invalid password hash")
	}
}
