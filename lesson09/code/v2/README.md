# V2 · 配置与日志

保留注册接口。通过 config.yaml 设置监听地址与日志级别，环境变量可覆盖文件。修改 log.level 可在运行中生效，监听地址和数据库连接要重启。演示热更新时请先移除 LOG_LEVEL 环境变量。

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
