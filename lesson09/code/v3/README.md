# V3 · 登录与会话

注册、登录、刷新、退出已接入。Go 演示程序依次验证旧刷新凭证不能重复使用、退出后不能刷新。

请使用 Go 1.25 或更高版本。先准备独立的 MySQL 库（可沿用 [V0 的启动说明](../v0/README.md)）。另行启动本机演示 Redis，只向本机映射端口。

在**本版本目录**启动。

```powershell
$env:FORUM_DSN = 'demo:demo_local@tcp(127.0.0.1:13306)/forum?parseTime=true'
$env:REDIS_ADDR = '127.0.0.1:6379'
$env:JWT_SECRET = [Convert]::ToHexString([Security.Cryptography.RandomNumberGenerator]::GetBytes(32))
go run .
```

另开终端，在同一个版本目录发送模拟请求。

```powershell
curl.exe -i http://127.0.0.1:8080/ping
go run ./demo
```

[返回主课件](../../lesson09.md)
