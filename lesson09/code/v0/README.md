# V0 · 从 HTTP 请求到 MySQL 的一次注册

使用 Go 1.25+ 和 MySQL 8。本目录包含完整工程。在 VS Code 中打开本目录，打开两个 PowerShell 终端。首次使用时运行 `go mod download`。

### 终端一 · 启动

已有专用的空 MySQL 数据库可直接设置 FORUM_DSN。下面的可选示例会启动一个临时 MySQL，端口 13306，仅供本机演示。停止容器后本次数据会消失。

```powershell
docker run -d --rm --name mini-forum-v0 -e MYSQL_RANDOM_ROOT_PASSWORD=yes -e MYSQL_DATABASE=forum -e MYSQL_USER=demo -e MYSQL_PASSWORD=demo_local -p 127.0.0.1:13306:3306 mysql:8.0
```

等 MySQL 完成首次初始化。可用 `docker logs mini-forum-v0 2>&1 | Select-String 'ready for connections'` 查看启动记录，确认端口 3306 就绪。示例账号仅用于这个本机临时库。

```powershell
$env:FORUM_DSN = 'demo:demo_local@tcp(127.0.0.1:13306)/forum?parseTime=true'
go run .
```

启动时会自动迁移 users 表。若 8080 端口占用，先停掉之前的示例服务。

### 终端二 · 请求演示

```powershell
go run ./demo
```

依次得到 201、409、400。客户端只用虚构密码，每轮生成一个新用户名。想看新记录时只查询公开字段。

```powershell
docker exec -it mini-forum-v0 mysql -udemo -p forum -e 'SELECT id,username,created_at FROM users ORDER BY id DESC LIMIT 3'
```

提示输入密码时使用上述演示密码。演示完按 Ctrl+C 停服务。若使用了本例的临时数据库，确认无需保留数据后执行 `docker stop mini-forum-v0`。

### 可选验证

仅在专用测试库设置 `FORUM_TEST_DSN` 后执行 `go test -v ./...`。测试会建表并写入演示记录，未配置时跳过集成测试。
