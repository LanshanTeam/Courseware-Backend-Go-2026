# V6 · Docker 部署

Compose 编排应用、MySQL、Redis。MySQL 数据保存在命名卷里。应用只向宿主机回环地址发布端口。

在**本版本目录**准备本地配置并等待三个服务就绪。PowerShell 7 示例：

```powershell
Copy-Item .env.example .env
$secret = [Convert]::ToHexString([Security.Cryptography.RandomNumberGenerator]::GetBytes(32))
(Get-Content .env -Raw).Replace('JWT_SECRET=',"JWT_SECRET=$secret") | Set-Content .env
docker compose up -d --build --wait
docker compose ps
```

使用示例的 8080 端口以运行下方演示。如果另设 FORUM_PORT，同时更新演示客户端中的地址。确认前几版服务已停止。再次部署同一个 MySQL 数据卷时，保留初始化所用的密码。

`docker compose logs app` 可看日志。演示结束用 `docker compose down` 停止容器并保留数据卷。

另开终端，在同一个版本目录发送模拟请求。

```powershell
curl.exe -i http://127.0.0.1:8080/ping
go run ./demo
```

[返回主课件](../../lesson09.md)
