# V1 · 构造函数注入

注册接口与 V0 一致。重点看 main.go 的 buildRouter，数据库连接现在由 main 传给 UserDAO。

请使用 Go 1.25 或更高版本。先准备独立的 MySQL 库（可沿用 [V0 的启动说明](../v0/README.md)）。

在**本版本目录**启动。

```powershell
$env:FORUM_DSN = 'demo:demo_local@tcp(127.0.0.1:13306)/forum?parseTime=true'
go run .
```

另开终端，在同一个版本目录发送模拟请求。

```powershell
curl.exe -i http://127.0.0.1:8080/ping
go run ./demo
```

[返回主课件](../../lesson09.md)
