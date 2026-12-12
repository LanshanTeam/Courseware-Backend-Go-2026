# 第 10 节课　单体架构开发实战

![Demo 的三层小楼，依次接收请求、核对业务规则、存取数据](images/demo.png)

## 第一章　从前几节课的作业说起

### 1.1 后端开发

还记得 Web 开发那节课最后留的作业吗？当时我们要写一个论坛的服务端，支持注册、登录、发帖、看帖、删帖等功能。后来学 MySQL 和 Redis 时，大家又尝试给通讯录加上数据库和缓存。

在这些过程中，大家应该能够明白后端其实就是负责业务逻辑与数据处理的，但是在实际生产环境中，后端是如何在互联网中发挥作用的呢？单独让你写一条 SQL，查出最新的十篇帖子，你大概知道怎么写。让你用 Gin 返回一段 JSON，你可能也觉得挺简单。但如果负责前端的同学来问你，“论坛首页我已经写好了，现在要把真实的帖子展示出来，你的接口怎么调？”这时候，你得把前面学过的东西连起来了。

比如，你们至少要商量清楚这么几件事。

- 前端应该往哪个地址发请求？想看第二页时，怎么告诉后端？
- 首页只展示标题和作者，点进去才看正文。这两次请求要拿的数据有什么区别？
- 如果论坛刚上线，一篇帖子都没有，前端怎么区分“暂时没有帖子”和“服务器出错了”？

这节课我们就把之前的论坛作业接着做下去，给它起个名字叫 **Demo**。我们会从一个能接收 HTTP 请求的 Go 程序开始，逐步把它做成一个可以注册、登录、发布和浏览帖子的论坛后端，最后用 Docker 把它跑起来。

### 1.2 单体架构是什么

先把论坛的功能分成两块。

| 模块 | 用户可以做什么 | 后端需要处理什么 |
| --- | --- | --- |
| 用户与登录 | 注册账号、登录、保持登录状态、退出登录 | 保存账号信息，核对登录凭证，识别当前用户，管理登录状态 |
| 帖子 | 发帖、翻看列表、阅读详情、删除自己的帖子 | 检查内容，保存和查询帖子，判断当前用户有没有删除权限 |

我们把这两块功能写在同一个 Go 项目里，一起编译成一个可执行程序，作为一个整体部署。这就是本节课采用的**单体架构**。对这个小论坛来说，一个这样的应用就可以承担接收请求、处理业务、读写数据和返回结果的工作。

拿发帖举个例子。用户填好标题和正文，点击“发布”。前端把内容发给后端，后端先确认用户是谁，再检查标题和正文是否符合要求。保存成功后，后端把新帖子的编号返回给前端，前端就能带着这个编号打开刚刚发布的帖子。

这个过程中，前端不需要知道后端用了哪条 SQL，也不用关心帖子表的字段是怎么设计的。只要双方约定好请求怎么发、结果怎么读，后端就可以逐步改进内部实现。接下来，我们先把这份约定写出来。

本节课我们用到的示例代码如下，分为不同的版本，我们在课程中一步步从几个最简单的v0框架写成一个v6版本的完整项目：
<details>
<summary><b>项目版本与代码索引</b> · 每个目录都是一个可以独立运行的 Go 项目</summary>

| 版本与启动说明 | 这一版回答什么问题？ | 关键代码 |
| --- | --- | --- |
| [热身 v0.1.0](code/v0.1.0/README.md) | 怎么收到第一次响应？ | [路由和入口](code/v0.1.0/main.go) |
| [V0](code/v0/README.md) | 用户名怎么存进 MySQL？ | [用户模型](code/v0/model/user.go) · [注册](code/v0/service/user.go) |
| [V1](code/v1/README.md) | Service 用的 DAO 从哪里来？ | [组装依赖](code/v1/main.go) |
| [V2](code/v2/README.md) | 注册失败后去哪儿找原因？ | [配置](code/v2/config/config.go) · [访问日志](code/v2/middleware/log.go) |
| [V3](code/v3/README.md) | 登录后怎样续期和退出？ | [认证逻辑](code/v3/service/auth.go) · [刷新会话](code/v3/dao/cache/token.go) |
| [V4](code/v4/README.md) | 谁可以删除帖子？ | [路由分组](code/v4/router/router.go) · [权限判断](code/v4/service/post.go) |
| [V5](code/v5/README.md) | 第二次查帖子还要读表吗？ | [详情查询](code/v5/service/post.go) · [Redis 封装](code/v5/dao/cache/post.go) |
| [V6](code/v6/README.md) | 三个容器怎么一起运行？ | [Dockerfile](code/v6/Dockerfile) · [Compose](code/v6/compose.yaml) |

切换版本前用 Ctrl+C 停止上一版，释放 8080 端口。V0 集中演示注册，只挂载注册路由。V1 起保留 `/ping`。这些目录名表示教学进度，和请求路径里的 API 版本各自独立。

### 1.3 最小链路——ping

打开 [最小示例的 main.go](code/v0.1.0/main.go)。如果暂时拿掉用户、帖子和数据库，后端还剩下什么？先看这三行。

```go
r.GET("/ping", func(c *gin.Context) { // 约定请求方法和路径
    c.JSON(http.StatusOK, gin.H{"message": "pong"}) // 写回状态码和 JSON
})
```

程序启动时，Gin 把路径和函数对应起来。等请求真的到了，函数才会执行。这里的 `c` 代表这一次请求的上下文，后面注册时读用户名、发帖时取登录身份、出错时返回提示，都会用到它。

```mermaid
sequenceDiagram
    participant C as 客户端
    participant G as Gin 路由
    participant H as 处理函数
    C->>G: GET /ping
    G->>H: 找到对应函数
    H-->>C: 200 OK · JSON 中的 message 为 pong
    C->>G: GET /posts
    G-->>C: 404 · 还没有注册这条路由
```

按[启动说明](code/v0.1.0/README.md)运行 `go run .`，另开终端访问 `http://127.0.0.1:8080/ping`。再把地址末尾换成 `/posts`。**第二次虽然是 404，服务器也确实收到了请求。** 假如把程序关掉再访问，客户端连 HTTP 状态码都拿不到。这就是排查接口时要先分清的两种情况。

也就是说，我们可以空写一个最简单的服务器接口，也就是ping，用于检测服务器是否正常开放，我们只需要对服务器发送/ping请求，并分析其返回的字段，就能知道服务器的健康信息，有时我们也把接口写作/health，在后端开发中，简称“心跳”

> [!NOTE]
> `/ping` 只用于检查 HTTP 服务能否应答，不计入八个业务接口。它没有查询数据库，所以收到 pong 也不能证明业务一定成功。

</details>

## 第二章　RESTful API 设计

### 2.1 CRUD 是什么？

大家在学数据库时已经写过增删改查。把这四个操作对应的英文单词首字母拿出来，就是 **CRUD**。以论坛里的一篇帖子为例：

![Gopher 在公告栏贴上海报、阅读海报、添一颗红心，最后把海报揭下。](images/crud.png)

*第三格里，海报上多了一颗心。还是原来那张海报，所以这次是 Update。要是旁边又贴了一张呢？*

| 操作 | 用户在页面上的动作 | 后端对数据做了什么 | 常见 SQL 操作 |
| --- | --- | --- | --- |
| Create（增） | 写完帖子，点击发布 | 新增一条帖子记录 | INSERT |
| Read（查） | 刷新首页，或点进某篇帖子 | 查询多条记录或指定的一条记录 | SELECT |
| Update（改） | 发现标题有错别字，改完保存 | 更新已有记录的部分字段 | UPDATE |
| Delete（删） | 删除自己发布的帖子 | 删除对应的记录 | DELETE |

我们常说一个项目“主要就是 CRUD”，通常是说它的核心业务围绕几类数据的增删改查展开。到了 Web 开发里，这四个字母还没说明用户怎么操作这些数据。

比如，数据库里删掉一条记录可能只需要一条 SQL。做成论坛的删除功能，你还得回答三个问题：要删除哪一篇？发请求的人是谁？这篇帖子是他发的吗？

所以这节课我们会把发帖、查列表、看详情和删帖完整走一遍。编辑帖子用来讲更新接口的设计，课堂不再重复实现。省下来的时间，我们用来解决上面那个“谁能删”的问题。

### 2.2 API 是什么

假设现在前后端分工合作，你负责后端，另一位同学负责论坛首页。你告诉他：“查帖子列表的函数我已经写好了，叫 GetPosts。”

但是他在浏览器里却看不到你 Go 程序里的 GetPosts 方法。在我们这个通过 HTTP 通信的项目里，他需要的是下面这些信息。

| 前端关心的问题 | 我们给出的约定 |
| --- | --- |
| 如何向后端发送请求 | 向 `/api/v1/posts` 发送 GET 请求 |
| 如何获取可查询信息？ | 带上查询参数 `page=1&page_size=10` |
| 成功时会拿到什么？ | HTTP 200，在响应的 `data` 字段里拿到帖子数组 |
| 没有帖子怎么办？ | HTTP 200，`data` 是空数组 `[]` |
| 传入参数非法 | HTTP 400，响应体给出错误信息 |

把请求方法、地址、参数、返回数据和可能出现的错误约定好，我们就设计出了一个 Web API。现在，前端可以先拿示例数据写页面，后端也可以开始实现查询逻辑。

### 2.3 RESTful 设计理念

REST（Representational State Transfer，表现层状态转移）是一种软件架构风格。它提出了六项约束。先借我们要做的论坛看看它们各自在说什么。

| 约束 | 放到论坛里怎么理解 |
| --- | --- |
| 客户端与服务端分离 | 浏览器决定帖子怎么排版，后端负责查询数据和检查权限。 |
| 无状态 | 每次请求都要带齐理解这次操作所需的信息。 |
| 可缓存 | 响应要让浏览器或中间缓存知道，结果能否复用、在什么条件下复用。 |
| 统一接口 | 不同资源遵循相同的交互规则，例如用 GET 读取帖子或用户资料。 |
| 分层系统 | 浏览器可以通过代理访问论坛，无须知道请求在后面经过了几台服务器。 |
| 按需代码（可选） | 服务端可以向浏览器提供可执行的脚本，例如用于实时预览帖子的 JavaScript。 |

**无状态，难道连用户发过的帖子都不能保存吗？**

当然可以。想象一下，你刚看完第一页，点击了“下一页”。如果浏览器只发来一句“下一页”，后端就得记住你上次看到了哪里。换成 `GET /api/v1/posts?page=2&page_size=10`，即使没收到过你上一次的请求，后端也知道该查哪一页。

无状态约束关心的是服务端是否需要记住前一次对话才能理解这次请求。帖子和用户资料可以保存在数据库里。后面我们会在每次删帖时带上身份凭证，也会用 Redis 管理刷新会话。后者保留了会话状态，是为了支持主动退出所做的工程取舍。

**统一接口，是说所有响应都要长得一样吗？**

看一个例子。前端拿到一条帖子链接，知道用 GET 可以读取它，看到响应头里的 `Content-Type: application/json` 就知道该怎么解析正文。换成用户资料，这些规则仍然适用。至于 JSON 里是否都有 `code` 和 `data`，则是我们团队自己约定的格式。

### 2.4 RESTful API

如果让你给查列表、查详情、发布和删除这四个功能起名字，你可能会想到下面这种写法。

```text
GET  /getPosts
GET  /getPostById?id=7
POST /createPost
POST /deletePost?id=7
```

这组接口可以工作。不过再加上用户、评论、收藏，每个功能都得重新约定一个动作名。查列表究竟叫 getPosts、listPosts 还是 getPostList？

把刚才讲的统一接口用到这里，可以先从一个习惯开始：**用 URI 标识资源，用 HTTP 方法表达要对资源做的操作**。

“资源”听起来有点抽象，在这个论坛里，一篇帖子就是一个资源，所有帖子组成一个集合。先用两个地址把它们区分开。

- `/posts` 表示帖子集合。
- `/posts/7` 表示这个集合中 ID 为 7 的帖子。

现在让同一个地址配上不同的 HTTP 方法，就会有不同的语义：

| HTTP 方法 | 路径 | 这次请求的意思 |
| --- | --- | --- |
| GET | `/posts` | 获取帖子列表 |
| POST | `/posts` | 往集合里新增一篇帖子，由服务端分配 ID |
| GET | `/posts/7` | 读取 7 号帖子 |
| PUT | `/posts/7` | 用提交的完整内容替换 7 号帖子的可编辑内容 |
| PATCH | `/posts/7` | 对 7 号帖子做局部修改，例如只改标题 |
| DELETE | `/posts/7` | 删除 7 号帖子 |

#### url

假设首页每页有 10 篇帖子，你点击了“下一页”。浏览器可以向这个地址发起 GET 请求。

```text
http://127.0.0.1:8080/api/v1/posts?page=2&page_size=10
```

![URL 的四个组成部分，以及四个帖子接口如何通过方法和路径找到处理函数](images/url-routing.svg)

先看问号左边。`http` 指明通信协议，`127.0.0.1:8080` 指向本机监听 8080 端口的程序。接下来才是 Gin 路由关心的路径 `/api/v1/posts`。其中 `/api/v1` 是我们约定的版本前缀，`/posts` 指向帖子集合。

问号右边叫查询字符串，多个参数用 `&` 分开。把 `page=2` 改成 `page=3`，Gin 仍然会执行同一个 `List` 函数。翻到哪一页，由函数读出参数之后决定。

**那我把 7 写在不同的位置，会发生什么？**

| 发出的请求 | 处理函数读到什么 | 返回的内容 |
| --- | --- | --- |
| `GET /api/v1/posts/7` | `c.Param("id")` 取到 `"7"` | 编号为 7 的一篇帖子，找不到就返回 404 |
| `GET /api/v1/posts?page=7` | `c.DefaultQuery("page", "1")` 取到 `"7"` | 第 7 页的帖子，没数据就返回 200 和空数组 |
| `GET /api/v1/posts?id=7` | 仍然进入 `List`，它没读取 `id` | 按默认分页返回第 1 页 |

最后一种写法尤其容易让人误判。请求成功了，返回的却是一组帖子。翻到 [V4 路由表](code/v4/router/router.go) 就能找到原因。Gin 先根据方法和路径匹配到列表，查询参数不会自动替你切换到详情函数。再看 [List 和 Detail](code/v4/handler/post.go)，取出来的 `"7"` 是字符串，还要转换为数字并检查范围。

> 图解参考 [2025 年课件的 RESTful 路由图](https://github.com/LanshanTeam/Courseware-Backend-Go-2025/blob/main/lesson10/images/RESTful.png)。本图只画了论坛实际实现的四条帖子路由，右侧列出成功时的结果。

### 2.5 JSON

前端用其他编程语言写页面，后端用 Go 定义帖子结构体。前端不认识 Go 的 Post 类型，双方怎么传一篇帖子？我们一般约定用 JSON（JavaScript Object Notation）描述数据。对象用花括号，数组用方括号，值可以是字符串、数字、布尔值、null，也可以继续嵌套对象和数组。比如列表可以是一组帖子对象。

JSON 是文本，人眼可以直接读，多数编程语言也都有现成的解析工具。Go 把结构体变成 JSON 的过程叫序列化（Marshal），把收到的 JSON 填进结构体叫反序列化（Unmarshal）。Gin 的 c.JSON 和 ShouldBindJSON 分别帮我们做了这两件事。

以后即使后端给帖子详情加上 Redis 缓存，只要接口约定没变，前端依然请求原来的地址。

浏览器发送查询请求时，直接调用接口：

```http
GET /api/v1/posts/7 HTTP/1.1
Host: localhost:8080
```

当我们使用POST方法调用相应接口上传帖子，则需要附带相应的信息内容，在这里也就是JSON信息：

```http
POST /api/v1/posts HTTP/1.1
Host: localhost:8080
Content-Type: application/json
Authorization: Bearer <access_token>

{
  "title": "GPT 6.3 Astra发布，仿佛核弹爆炸",
  "content": "我在椅子上眩晕瘫坐，仿佛看到核弹爆炸......"
}
```


请求头和正文之间有一个空行。Content-Type 告诉后端正文按 JSON 解析，Authorization 携带身份凭证。标题和正文是这次要提交的数据

把这两条请求和前面的分页放在一起看，Gin 从哪里读取每种信息？

| 位置 | 内容 | 在 Gin 里怎么取 |
| --- | --- | --- |
| 路径参数 Path | /api/v1/posts/:id | `c.Param("id")` |
| 查询参数 Query | `/api/v1/posts?page=2` | `c.DefaultQuery("page", "1")` |
| 请求头 Header | 凭证、正文格式等请求信息 | `c.GetHeader("Authorization")` |
| 请求体 Body | 标题、正文等要提交的数据 | `c.ShouldBindJSON(&req)` |

**为什么不顺便把作者 ID 也放进请求体里？** 因为任何人都可以修改自己发出的 JSON。假如后端直接相信 `"author_id": 7`，别人就可以冒充 7 号用户发帖。后端应该从验证过的身份凭证里确定作者。

### 2.6 HTTP 状态码与统一响应体

**HTTP 状态码是什么？** 刚才请求 `/ping` 的时候，终端第一行会显示 `HTTP/1.1 200 OK`。中间的三位数字 `200` 就是状态码。就算还没打开响应正文，客户端也已经知道这次请求成功了。

把刚才的 GET 换成发帖的 POST。两次都成功，为什么一个返回 200，一个返回 201？查帖子时，服务端把查到的内容交给你。发帖时，服务端还创建了一条新记录。HTTP 用不同的状态码把这点差别告诉调用者。

| 看第一位 | 表达的意思 | 在哪里能看到 |
| --- | --- | --- |
| 1xx | 处理还在继续 | `100 Continue` 表示可以继续发送请求体 |
| 2xx | 请求成功 | 200 查询成功，201 创建成功，204 成功且没有响应正文 |
| 3xx | 重定向或复用已有结果 | 301 指向新地址，304 表示可以继续用已有的缓存 |
| 4xx | 当前请求无法按要求完成 | 400 参数有误，401 缺少有效凭证，403 没有权限，404 找不到资源 |
| 5xx | 服务端未能完成请求 | 500 内部错误，503 服务暂时不可用 |

> [!TIP]
> 前端调用删除接口时，拿到 204 就可以把帖子从页面移除了。如果接着要求客户端把空正文解析成 JSON，反倒会在删除成功后报解析错误。

轮到注册，用户名太短和密码太短都可能得到 400。前端知道请求需要修改，但该给用户显示什么提示？这时就轮到我们自己约定的响应正文了。

开始写项目时，每写一个接口，就单独定义一个响应结构体。登录要返回令牌，发帖要返回帖子，单独定义看起来很自然。写着写着我发现，几乎每个结构体里都有一份 `Code` 和 `Message`。要是想再加个方便查日志的请求编号，难道每个结构体都要改一遍？

大家还记得 lesson02 学过的泛型吗？这里刚好能用上。把每次都要写的字段提出来，留一个位置给各个接口自己的数据。

于是，我们就可以写一个通用的响应结构体

```go
// T 由具体接口决定。查询详情时是一篇帖子，查列表时是一组帖子。
type Response[T any] struct {
    Code      int    `json:"code"`                 // 业务码，本项目用 0 表示成功
    Message   string `json:"message"`              // 对调用者有用的简短说明
    Data      T      `json:"data"`                 // 这次请求返回的业务数据
    RequestID string `json:"request_id,omitempty"` // 有请求编号时再输出，方便查日志
}
```

假设已经定义了帖子结构体 `Post`，那么详情接口用 `Response[Post]`，列表接口用 `Response[[]Post]`。登录也可以保留自己的 `LoginResponse` 来装两种令牌，再把它放进 `Response[LoginResponse]`。这样，每个接口只需要关心自己多出来的那部分数据。

继续看刚才的发帖请求。假设当前用户的 ID 是 3，后端给新帖子分配的 ID 是 7，下面省略创建时间和请求编号，只看主要字段。

```http
HTTP/1.1 201 Created
Content-Type: application/json

{
  "code": 0,
  "message": "success",
  "data": {
    "id": 7,
    "author_id": 3,
    "title": "GPT 6.3 Astra发布，仿佛核弹爆炸",
    "content": "我在椅子上眩晕瘫坐，仿佛看到核弹爆炸......"
  }
}
```

前端拿到 201，知道帖子已经创建成功。接着读出 `data.id`，就可以跳到详情页，通过 `GET /api/v1/posts/7` 加载这篇帖子。

如果用户只在标题栏里敲了几个空格呢？后端拒绝保存这条数据，并告诉用户应该改哪里。

```http
HTTP/1.1 400 Bad Request
Content-Type: application/json

{"code":10001,"message":"标题和正文不能为空","data":null}
```

**有了 HTTP 状态码，为什么还要一个业务码？** 假设标题为空和页码小于 1 都返回 400。前端可以根据业务码区分这两种情况，例如发帖时收到 10001 就提示检查标题和正文，收到 10002 就提示检查页码。这样，即使后来修改了提示语，前端也不用跟着改判断条件。这里的数字是项目内部约定，HTTP 协议没有规定它们的含义。

再看删除帖子。同一个按钮，为什么有时应该让用户登录，有时却应该提示他没有权限？

![公告栏上的同一张帖子。没出示凭证时返回 401，蓝色圆点与作者的星标不符时返回 403，星标作者本人删除成功返回 204。](images/delete-permissions.png)

*看中间一格，蓝帽同学已经出示了有效证件。再给他换一张同样身份的证件，能让他撕下星标同学的海报吗？*

| 发生了什么 | HTTP 状态码 | 前端拿到结果后可以做什么 |
| --- | --- | --- |
| ID 写成了 abc | 400 Bad Request | 检查拼接请求地址的代码 |
| 没带有效的登录凭证 | 401 Unauthorized | 尝试刷新凭证，必要时提示重新登录 |
| 已经登录，但这篇帖子属于别人 | 403 Forbidden | 提示没有删除权限 |
| ID 合法，但帖子已经不存在 | 404 Not Found | 刷新列表，移除过期的展示内容 |
| 作者删除成功 | 204 No Content | 从列表移除帖子，无须再解析 JSON 正文 |
| 查询时数据库发生异常 | 500 Internal Server Error | 提示稍后重试，保留请求编号方便排查 |

这里特别容易混淆的是 401 和 403。拿论坛来说，401 表示后端还不能确认你是谁；403 表示已经认出你了，但你无权删除别人的帖子。换个账号重新登录可能改变权限，单纯给原账号刷新凭证不会让它变成作者。

### 2.7 Demo 的八个接口

下面列的是最终版的接口约定。表中成功返回的数据都放在 `data` 字段里。删除和退出成功时使用 204，响应没有正文，也就不用再包一层 JSON。

#### 帖子模块

| 功能 | 方法与完整路径 | 请求参数 | 成功响应 |
| --- | --- | --- | --- |
| 发布帖子 | `POST /api/v1/posts` | 登录凭证；JSON 中的 title、content | 201，返回新帖子，包含服务端分配的 id |
| 帖子列表 | `GET /api/v1/posts` | 可选查询参数 page、page_size，默认第 1 页、每页 10 条，最多 50 条 | 200，返回数组，没数据时返回 `[]` |
| 帖子详情 | `GET /api/v1/posts/:id` | 路径中的帖子 ID，必须是正整数 | 200，返回一篇帖子 |
| 删除帖子 | `DELETE /api/v1/posts/:id` | 路径中的帖子 ID 和作者的登录凭证 | 204，无响应正文 |

这里的 `:id` 是 Gin 注册路由时用的占位符。假如你要查 7 号帖子，实际发出的请求应该是 `GET /api/v1/posts/7`。把 `:id` 原样复制进地址栏，后端收到的就是字符串 `":id"`，自然转不成数字。

#### 用户与登录模块

| 功能 | 方法与完整路径 | JSON 请求体字段 | 成功响应 |
| --- | --- | --- | --- |
| 注册 | `POST /api/v1/auth/signup` | username、password | 201，返回用户 ID 和用户名 |
| 登录 | `POST /api/v1/auth/login` | username、password | 200，返回 access_token 和 refresh_token |
| 刷新登录凭证 | `POST /api/v1/auth/refresh` | refresh_token | 200，返回一对新凭证 |
| 退出登录 | `POST /api/v1/auth/logout` | refresh_token | 204，撤销当前刷新会话，无响应正文 |

前面说路径尽量用资源名，为什么这里又出现了 login 和 logout？帖子接口适合围绕资源设计，登录、刷新、退出描述的是一组认证操作。本项目给它们使用容易理解的动作名，统一放在 `/auth` 下。团队也可以把登录状态看作“会话”来设计接口。选哪种方式都要让调用者清楚地知道它会改变什么状态。

**把八个接口串起来看。** 新用户先注册并登录。看首页时查列表，点进某个帖子时查详情。自己发帖时带上登录凭证，发布成功后拿到新 ID。如果访问凭证过期，就尝试刷新。想撤回帖子时带上凭证和帖子 ID 发起删除，最后退出登录。

八个接口已经定下来了。我们从第一个用户注册开始，看看一个接口在 Go 项目里到底要写在哪些地方。

## 第三章　架构设计与三层架构

### 3.1 架构设计

前面讲 Gin 时，我们可以直接在路由后面写一个匿名函数/ping，收到请求就返回 pong。照这个写法，注册接口也可以在一个函数里完成。先把这个函数要做的事情按顺序写成伪代码

例如一个注册功能：

```text
收到 POST /api/v1/auth/signup
    读取 JSON，检查用户名和密码的格式
    查询用户表，看这个名字有没有人用
    如果已经有人用了，返回 409
    计算密码哈希，保存用户记录
    创建成功，返回 201 和新用户的编号
```

写到这里，我们突然又想到，要在注册页面加一个提示，用户刚填完名字就能看到“这个名字已经被占用了”，不用填完密码、点了注册才知道。

查询用户名的逻辑刚刚写过，可直接调用注册函数显然不合适，它还会创建账号。最容易想到的办法，就是把查重的几行代码复制过去。

再过几天，论坛规定几个特殊的用户名要留给管理员。数据库里虽然没人叫这个名字，普通用户也不能注册。要是两个地方只改了一个，页面上就会显示“可以注册”，点提交却失败了。

这就是我们拿来讲分层与架构的例子。**查数据库里有没有这个名字**和**判断这个名字能不能注册**，一开始看起来像同一件事，需求稍微变一下，区别就出来了。

这样慢慢修修补补，我们就写出了一个臃肿的“屎山”，而一切都要源于我们垃圾的“架构设计”——**恶魔小时候也很可爱**

![最初只有巴掌大的代码恶魔，随着补丁和缠绕的线缆越来越多，最后挤满了整张桌子。](images/code-devil.png)

*第一天只是顺手加了一个判断。后来每次想改注册规则，都得先找出还有哪几个接口抄过那段代码。*

软件行业和建筑行业比较像，如果说我们的产品是一栋高楼大厦，那么程序代码就是建筑高楼的砖坯（我们每天的工作就像是在不停"搬砖"）。如果说软件架构是高屋建瓴，那么程序代码是软件架构能够准确落地的关键构成。

程序代码如此重要，那么有一个好的代码架构的重要性不言而喻。一个好的软件架构能够让开发人员快速响应业务变化、提高软件的整体开发和维护效率。

一个好的架构，其终极目标应当是，用最小的人力成本满足构建和维护该系统的需求。

也就是说，好的架构目标应当是降低人力成本，这里包括的不仅仅是开发成本，还有构建运维成本。而增加软件可变性就是架构达到最终目标的核心途径，即架构主要是通过增加软件的可变性来降低人力成本，毕竟，捏橡皮泥比你在石头上雕刻要轻松得多。

一个不太好的架构，在项目初期有时难以察觉，因为此时项目模块少，功能少，依赖关系显而易见，一切显得毫无恶意，甚至有点简洁美。但是，恶魔小时候往往也很可爱。随着项目的增长，模块增加了，开发人员变多了，恶魔长大了。架构带来的问题逐渐暴露了出来，混乱的层次关系，毫无章法的依赖关系，模块权责不清等问题接踵而至。

对开发人员而言，项目理解成本不断增加，添加小功能都要先理清好几个模块的调用关系，难以测试导致上线后 bug 防不胜防，组件无法复用。项目逐渐长成大家闻风丧胆，避而不及的“大恶魔”。

#### 架构的理解成本

架构是有一定理解成本的，甚至架构设计之初会增加一定的系统理解成本，但是一个好的架构理解成本一定不会很高，因为架构的理解也是人力成本。在理解架构设计的意图之前，因为其增加系统的理解成本而否定它的必要性是不合逻辑的。

好的架构，其关键意义在于降低项目发展过程中整体理解成本。

也就是说，架构良好的项目随着业务复杂度增加，项目理解成本增长也是缓慢的。架构不合理的项目随着业务复杂度的增加，整体理解成本可能是指数增长的。

![业务复杂度与理解成本的关系（示意图）](https://raw.githubusercontent.com/LanshanTeam/Courseware-Backend-Go-2025/main/lesson10/images/structure3.png)

#### 如何做架构设计

**解耦**

- **内聚**看一个模块里面的代码是不是在做同一件事。注册和登录都要按用户名查用户，把这类数据库操作放在一起，改表结构时就知道去哪里找。
- **耦合**看改一处会牵动多少别的代码。假如前端把输入格式从 JSON 换成表单，连查重用的 SQL 都要跟着改，说明两件事绑得太紧了。

模块之间需要协作，当然会有依赖。我们能做的是让它们只了解完成协作所需的部分。

**分层**

接收注册请求的函数先把数据读出来，交给负责注册规则的函数。后者需要查重时，再调用访问数据库的函数。这样前端换一种提交方式，我们先看接收请求的那部分就够了。

**封装**

注册和登录都涉及密码处理。把生成哈希和校验密码的细节收进一个包，注册调用 `password.Hash`，登录调用 `password.Compare`。调用方只需要知道传什么、会得到什么、出错了怎么办。

把这三件事放回一个完整的注册请求里看。

### 3.2 三层架构

回头看开篇图里的橙色纸条。楼上的 Gopher 负责接收请求，中间那位核对业务规则，楼下那位查找和保存记录。换成注册接口，纸条上写的是用户名和密码。走到最下面时，交给数据库保存的密码已经变成了哈希值。三层在同一个程序里，通过 Go 函数互相调用。

![蓝色箭头向下表示函数调用，绿色箭头向上表示返回结果，三层在同一个 Go 程序中](images/three-tiers.svg)

顺着左边往下读，Handler 收到用户名和密码，Service 决定先查重，再生成密码哈希，最后调用 DAO 写入用户表。沿右边往回读，数据库生成的 ID 被填回 User，Service 只挑出 ID 和用户名，Handler 才把结果写成 JSON。图里把查重和新增画在一起，实际是两次数据库操作。

假如名字已经有人用了呢？查重依旧会走到 DAO，返回结果之后，Service 就能结束注册，后面的哈希和写入都不用做。

传统的三层架构把应用分成表示层、业务逻辑层和数据访问层。往届课件常把对外处理请求的这一层叫作 API 层。沿用今年 Web 课的命名，我们把处理 HTTP 请求的函数放进 handler 包。

| 传统分层 | 论坛里的代码 | 注册时具体做什么 |
| --- | --- | --- |
| 表示层（Presentation Layer） | Handler | 从 JSON 取出用户名和密码，检查输入格式，把结果写成 HTTP 响应 |
| 业务逻辑层（Business Logic Layer） | Service | 判断用户名能否注册，调用密码哈希工具，组织创建用户的步骤 |
| 数据访问层（Data Access Layer） | DAO | 通过 GORM 查询用户、写入用户表，返回结果和错误 |

这里的 DAO 是 Data Access Object 的缩写。同学们后面看到的 `dao/mysql` 和 `dao/cache` 都属于数据访问层。注册阶段只需要 MySQL，等用到 Redis 时我们再加 cache 包。

三层都在同一个 Go 程序里运行，层与层之间直接调用函数。即使把三个函数暂时写在同一个文件里，也能按职责分层。等职责分清了，再来看代码放在哪个目录就容易多了

### 3.3 Handler，Service以及DAO
Handler层要做的事，就是对请求进行解析，并根据解析信息，选择执行业务逻辑代码与返回响应

假设有人注册时填了用户名 `Claran`。下面三段代码摘自注册流程的不同位置，先看谁调用谁、各自返回什么。

#### Handler 接收请求

```go
var req dto.SignUpRequest
if err := c.ShouldBindJSON(&req); err != nil {
    // 请求格式有误，直接返回 400，不再查数据库。
    response.Fail(c, http.StatusBadRequest, 10003, "请检查用户名和密码")
    return
}

// 执行详细业务逻辑，传给 Service 的是注册需要的数据，不需要把整个 Gin 上下文交给它。
result, err := service.SignUp(req)
```

Handler 拿到结果后再决定 HTTP 响应。比如创建成功返回 201，用户名冲突返回 409。这里先看最容易混淆的一点：用户名没填，Handler 读完请求就能发现。用户名已经被别人注册了，光看这次请求可看不出来。

#### Service 决定能不能注册

Service 层负责业务判断。比如注册时，用户名能不能用，由 Service 根据查重结果决定。至于去哪个表、用什么条件查，交给 DAO。这里要分清两种情况。

```go
// SignUp 内部，先判断查询本身有没有成功。
exists, err := mysql.UserExists(req.Username) // 访问DAO层
if err != nil { // 查重失败，还不能判断用户名是否可用
    return dto.SignUpResponse{}, fmt.Errorf("check username: %w", err)
}
if exists { // 查重成功，用户名已被占用
    return dto.SignUpResponse{}, ErrUsernameTaken
}
```

接下来，Service 调用封装好的 bcrypt 函数处理密码，构造用户记录，再交给 DAO 写入。我们说的“组织业务流程”，具体就是决定这些操作的顺序，以及哪一步失败后该停下来。

#### DAO 负责跟数据库打交道
DAO层则是单独负责与数据库进行交互的一层

```go
// UserExists 只回答用户表中有没有这条记录。
func UserExists(username string) (bool, error) {
    var count int64
    // 查询数据库
    err := DB.Model(&model.User{}).
        Where("username = ?", username).
        Count(&count).Error
    return count > 0, err
}
```

如果以后要限制某些名字注册，改的是 Service 里的注册规则。DAO 仍然如实回答数据库里有没有这个名字。否则，登录时复用同一个查询函数，就可能把一个根本不存在的账号当成已注册用户。

还有一个细节。两个人同时注册同一个名字，都有可能在对方写入前查到“还没人用”。所以用户表还需要唯一索引，写入时遇到用户名冲突也要按注册冲突处理。

我们会发现，貌似真正执行业务代码的都是service层，handler和dao不过是在解析请求与访问数据库而已。往届课件把这种分工概括为**两边薄，中间厚**。这里说的厚薄看的是业务规则集中在哪里

### 3.4 DTO
DTO（Data Transfer Object，数据传输对象），负责规定数据在后端业务中需要传输的对象信息与结构

回到注册接口。前端提交用户名和密码，数据库要存用户名和密码哈希，注册成功后前端又只需要用户 ID 和用户名。同一个用户，在这三个地方需要的字段并不一样。

![同一次注册的三份材料，依次是申请表、内部档案和发给学生的证件。](images/signup-dto.png)

*对照三格看下面的结构体。申请表上有密码，档案里存密码哈希，交还给用户的证件只需要编号和用户名。*

先看接口两端。在 `dto/user.go` 里，我们用两个 DTO分别约定前端能提交什么、后端会返回什么。

```go
// 用户注册时只填这两项。用户 ID 由数据库分配。
type SignUpRequest struct {
    Username string `json:"username" binding:"required,min=3,max=32"`
    Password string `json:"password" binding:"required,min=8"`
}

// 注册成功后，前端只需要知道新账号的 ID 和用户名。
type SignUpResponse struct {
    ID       uint   `json:"id"`
    Username string `json:"username"`
}
```

再看 `model/user.go`。这里的 Model 描述一条用户记录，GORM 用它读写 MySQL。

```go
type User struct {
    ID           uint   `gorm:"primaryKey"`
    Username     string `gorm:"uniqueIndex"` // 数据库保证用户名不重复
    PasswordHash string `json:"-"`           // 即使误用 JSON 序列化，也跳过密码哈希
    CreatedAt    time.Time
    UpdatedAt    time.Time
}
```

把三个结构体连起来看，最容易看出区别的就是密码。Handler 把用户输入的密码接到 `req.Password`，Service 调用封装好的 bcrypt 函数得到哈希，交给 DAO 保存的是带有 `PasswordHash` 的 User。写入成功后，只取出 ID 和用户名组成 `SignUpResponse`，再放进第二章讲过的统一响应体的 `data` 字段。

以后给用户表加一个字段，注册接口也不会自动把它发给前端。要让前端看到这个字段，我们得明确地把它加进响应 DTO。

### 3.5 三层架构和洋葱模型是什么关系？

lesson05 讲中间件时，把执行顺序画成了 A → B → C → B → A。现在我们把中间的业务处理函数展开，看看注册时会发生什么。

```text
请求进入日志中间件，生成请求编号
    ↓ c.Next()
    Handler 解析注册请求
        → Service 判断能否注册
            → DAO 查询、写入 MySQL
            ← 返回查询或写入结果
        ← 返回注册结果或错误
    Handler 写入 HTTP 响应
    ↓ c.Next() 后面的代码继续执行
日志中间件记录请求编号和最终状态码
```

Handler 在用户名冲突时提前 `return`，为什么还看得见 409 的访问日志？这里的 `return` 结束的是 Handler。外层中间件等 `c.Next()` 返回后，还能通过 `c.Writer.Status()` 读到刚才写入的状态码。

洋葱模型解释的是中间件在请求处理前后怎么执行。三层架构解释的是进入 Handler 以后，各部分代码怎么分工。注册接口本身不要求先登录，等后面写发布帖子接口时，再加上验证身份的中间件。

### 3.6 通用应用目录分层

把同学的项目拉下来一看，怎么连 `handler` 都没有？点开 `app/api`，里面又是熟悉的 `ShouldBindJSON` 和 `c.JSON`。原来他把处理 HTTP 请求的代码放在了这里。

再看几个开源项目，根目录里多了 `cmd`、`internal`、`pkg`。刚刚讲完 Handler、Service、DAO 三层，怎么又多了三层？

这就是我们要补充的，一个完整的项目应该有的目录结构：

```text
demo/
├── go.mod
├── cmd/                        # 可以分别编译、独立运行的程序
│   ├── forum/main.go           # 启动论坛服务
│   └── demo/main.go            # 模拟前端发请求
├── internal/                   # 这里的包供当前目录树内的代码使用
│   ├── handler/                # 处理 HTTP 请求
│   ├── service/                # 编排注册、登录、发帖等业务
│   ├── dao/                    # 读写 MySQL、Redis
│   ├── dto/                    # 请求与响应结构体
│   └── password/               # 生成和校验密码哈希
├── pkg/
│   └── forumclient/            # 可选，供其他 Go 项目调用论坛 API
├── api/                        # 接口定义文件
├── configs/                    # 示例配置
├── scripts/                    # 构建、启动等脚本
├── deployments/                # 部署配置
└── README.md
```

> [!NOTE]
> 这是为了对照不同项目而画的目录示意图。课件源码采用更简单的布局，服务端入口是 [main.go](code/v5/main.go)，演示客户端入口是 [demo/main.go](code/v5/demo/main.go)。运行时仍然用 `go run .` 和 `go run ./demo`。


#### `cmd/` ：启动目录与初始化
当前项目的可执行文件。cmd 目录下的每一个子目录名称都应该匹配可执行文件。比如果我们的项目是一个 grpc 服务，在 /cmd/myapp/main.go 中就包含了启动服务进程的代码，编译后生成的可执行文件就是myapp

不要在 /cmd 目录中放置太多的代码，我们应该将公有代码放置到 /pkg 中，将私有代码放置到 /internal 中并在 /cmd 中引入这些包，保证 main 函数中的代码尽可能简单和少。

看看刚才的两个入口。论坛启动后会一直等别人发请求。演示客户端主动注册、登录、发帖，跑完一轮就退出。它们各有一个 `main` 函数，运行的时机也不一样。

如果把两个 `main.go` 放在同一个目录、同一个包里，编译时就会遇到 `main` 重复定义的问题。常见做法是把两个程序分开放，每个子目录对应一个 `package main`。按上面的布局，在项目根目录就可以分别执行：

```bash
go run ./cmd/forum   # 终端一，启动服务
go run ./cmd/demo    # 终端二，发送请求
```

入口里通常写读取配置、初始化数据库、组装路由和启动服务的代码。至于“用户名重了怎么办”“谁有权删帖”，即使项目只有这一个入口，也应该留给业务层。只有一个程序时，直接把 `main.go` 放在根目录也很方便。

#### `internal/` 内部代码

**私有的**应用程序代码库。这些是不希望被其他人导入的代码。请注意：这种模式是 Go **编译器强制执行**的。有关更多细节，请参阅 Go 1.4 的 [release notes](https://golang.org/doc/go1.4#internalpackages)。并且，在项目的目录树中的**任意位置都可以有 internal 目录**，而不仅仅是在顶级目录中。

私有代码推荐放到 `/internal` 目录中，真正的项目代码应该写在 `/internal/app` 里，同时这些内部应用依赖的代码库应该在 `/internal/pkg` 子目录和 `/pkg` 中，下图展示了一个使用 `/internal` 目录的项目结构：

```mermaid
flowchart TB
    subgraph root["demo/"]
        direction TB
        cmd["cmd/"] --> forum["forum/main.go"]
        cmd --> demo["demo/main.go"]
        inside["internal/"] --> app["app/ · 论坛业务"]
        inside --> helper["pkg/ · 内部共用工具"]
        publicPkg["pkg/"] --> client["forumclient/ · 对外客户端"]
    end
    site["另一个项目 · 校园首页"] -->|"可以导入"| client
    site -.->|"禁止导入"| helper
    style inside fill:#ffedd5,stroke:#c2590c,color:#713100
    style helper fill:#ffedd5,stroke:#c2590c,color:#713100
    style client fill:#dcfce7,stroke:#14804a,color:#10522f
```

*两处目录都叫 `pkg`。校园首页能用哪一个？沿着目录往上看，橙色的那个在 `internal` 里面，绿色的那个在外面。图中展示的是一种可选布局。*

当我们在其他项目引入包含 `internal` 的依赖时，Go 语言会在编译时报错：

```Plaintext
An import of a path containing the element “internal” is disallowed
if the importing code is outside the tree rooted at the parent of the
"internal" directory.
```

**判断范围有个简单办法。找到 `internal`，往上退一级，以这个父目录为起点看整棵目录树。** 把同一个包换个位置，允许导入它的范围也会变化。

| DTO 放在哪里 | `cmd/forum` 能导入吗 | `cmd/demo` 能导入吗 | 目录树外的独立项目能导入吗 |
| --- | --- | --- | --- |
| `internal/dto` | 能 | 能 | 不能 |
| `cmd/forum/internal/dto` | 能 | 不能 | 不能 |

第二行里，`internal` 的父目录变成了 `cmd/forum`，而 `cmd/demo` 是它的兄弟目录。即便两个程序共用同一个 `go.mod`，也不能跨过这条边界。

这里还容易跟大小写搞混。`SignUpRequest` 首字母大写，说明能导入这个包的代码可以使用它。能否导入这个包，还得看 `internal` 所在的位置。

#### `pkg/` 里到底应该放什么？

**外部应用程序**可以使用的库代码（如，`/pkg/mypubliclib`）。其他项目将会导入这些库来保证项目可以正常运行，所以在将代码放在这里前，一定要三思而行。请注意，`internal` 目录是一个更好的选择来确保项目私有代码不会被其他人导入，因为这是 Go 强制执行的。使用 `/pkg` 目录来明确表示代码可以被其他人安全的导入仍然是一个好方式。Travis Jeffery 撰写的关于 [I’ll take pkg over internal](https://travisjeffery.com/b/2019/11/i-ll-take-pkg-over-internal/) 文章很好地概述了 `pkg` 和 `inernal` 目录以及何时使用它们。

`/pkg` 在许多开源项目中都使用了，但**未被普遍接受，并且 Go 社区中的某些人不推荐这样做**。

如果**项目确实很小**并且嵌套的层次并不会带来多少价值（除非你就是想用它），那么就不要使用它。**但当项目变得很大，并且根目录中包含的内容相当繁杂**（尤其是有很多非 Go 的组件）时，可以考虑使用 `/pkg`。

例子：

- [prometheus](https://github.com/prometheus/prometheus) 上报和存储指标的时序数据库
- [istio](https://github.com/istio/istio) 服务网格 2.0
- [kubernetes](https://github.com/kubernetes/kubernetes) 容器调度管理系统
- [grafana](https://github.com/grafana/grafana) 展示监控和指标的仪表盘

> 注：
>
> - 对于 `pkg` 目录，如果是在**微服务下，更我建议尽量不使用它**。因为微服务，每个服务都会相对简单，也就是**项目都比较小** pkg 不会带来多大价值。
> - 如果有**公用的代码**，这里更建议大家将这类代码做成**私有库（go module）**，供其他项目复用，**做了物理隔离，更有利于代码的抽象**。
> - 但是，有一种情况，可以考虑使用 `pkg`，那就是有一类**公用的代码只在有限几个项目中可公用**。比如：在**权限服务**中需要使用到**用户服务**的 `User` 结构体，那这种公用的代码，可以考虑放在用户服务的 `pkg` 中，供权限服务引用。
>
> 注：在 Go 语言中组织代码的方式还有一种叫”平铺“的，也就是**在根目录下放项目的代码**。这种方式在很多**框架或者库**中非常常见，如果想要引入一个使用 pkg 目录结构的框架时，我们往往需要使用 `github.com/golang/project/pkg/somepkg`，当代码都平铺在项目的根目录时只需要使用 `github.com/golang/project`，很明显地减少了引用依赖包语句的长度。所以，对于一个 Go 语言的**框架或者库，将代码平铺在根目录下也很正常**，但是在一个 Go 语言的**服务中使用这种代码组织方法可能就没有那么合适了**。



| 代码 | 谁需要它 | 放在哪里比较合适 |
| --- | --- | --- |
| `Hash` 和 `Compare` | 论坛自己的注册、登录逻辑 | 本课放在 [util/password](code/v3/util/password/bcrypt.go)，按上图也可以放在 `internal/password` |
| `SignUpRequest` | 同一项目里的服务端和演示客户端 | 本课放在 [dto](code/v5/dto/user.go)，需要限制导入范围时可放在 `internal/dto` |
| 封装了查询帖子的 Go 客户端 | 另一个独立开发的校园首页项目 | 可以提供 `pkg/forumclient`，也可以直接提供顶层的 `forumclient` 包 |

前两个例子都涉及复用，但使用者仍然是我们自己。第三个例子就不同了。假设负责校园首页的同学想在首页展示论坛最新的十篇帖子。他用 Go 开发，不想每次都自己拼 URL、发 HTTP 请求、解析统一响应体。我们可以把这些细节封装起来，提供一个客户端包。下面是设想中的调用方式：

```go
import "example.com/mini-forum/pkg/forumclient"

// 校园首页只关心要取哪一页、每页多少条。
client := forumclient.New("http://127.0.0.1:8080")
posts, err := client.ListPosts(ctx, 1, 10)
```

这个包里可以放 `client.go` 管理服务地址和 HTTP 客户端，放 `post.go` 定义 `ListPosts` 以及返回给调用者的帖子摘要。调用者拿到标题和帖子 ID 就能展示首页，完全不用知道论坛用哪张表、Redis 的键叫什么。

**为什么不干脆把 `dao/mysql` 搬到 `pkg`，让对方直接查？** 那样对方就得连接我们的数据库，还要跟着我们一起维护表结构。以后论坛把帖子拆表，明明首页展示的内容没变，对方却可能要改代码。对外提供客户端包，维护好请求和返回值的约定，就可以把这些变化留在论坛内部。

再看一个容易犯的错误。为了让别的项目拿到用户名，直接把 [model.User](code/v0/model/user.go) 放到 `pkg` 下。点开它就能看到，里面还有 `PasswordHash` 和 GORM 标签。即使 `json:"-"` 能让 JSON 序列化跳过密码哈希，导入这个包的 Go 代码仍然能访问这个导出的字段。对外只需要 ID 和用户名，就单独定义一个只包含这两个字段的类型。

> [!TIP]
> `pkg` 只是社区中常见的命名约定。Go 不会自动把里面的标识符导出，也不会阻止其他项目导入顶层的普通包。看到 `internal/pkg/password` 时，起限制作用的仍然是外层的 `internal`。

**什么时候可以省掉 `pkg`？** 我们的论坛暂时只提供 HTTP 接口，其他语言写的前端照样能用，所以本课没有创建 `pkg`。如果整个项目本来就是一个 Go 库，把包直接放在模块根目录，导入路径还更短。等客户端有了自己的使用者、需要单独发版本时，再考虑把它拆成独立的 Go module。

#### `vendor/` 放的是谁的代码？

项目里用到了 Gin、GORM 和 Zap，为什么目录树里找不到它们的源码？平时 Go 会把下载的模块放进模块缓存。需要把构建和测试用到的依赖源码随项目一起保存时，可以在模块根目录执行 `go mod vendor` 生成 `vendor/`。这里放的是依赖副本，自己写的论坛客户端和密码工具都有各自的包，不用手工塞进来。

#### `api/` 和 `web/`

同学来问“注册接口收什么字段”，你可以把第二章的接口表发给他。接口多了以后，团队也可以把这些约定写成工具能够读取的文件，统一放在 `api/` 里。

```text
api/
├── http/
│   ├── auth.yaml       # 注册、登录的路径、请求字段和响应格式
│   └── post.yaml       # 帖子列表、详情等接口定义
└── proto/
    └── post.proto      # 如果还提供 RPC 接口，可以在这里描述消息和方法
```

这里按协议区分目录，再按业务拆文件。只提供 HTTP 接口时，保留一份 `api/openapi.yaml` 也可以。要是论坛还负责把网页发给浏览器，页面模板、样式、脚本等可以放在 `web/`。本课只返回 JSON，暂时用不到这些文件。

#### Web 应用目录

往届项目里还会看到另一种写法，`app/api` 下面放的全是 Go 文件。怎么判断这里的 `api` 是什么意思？打开一个文件看一眼。写着路径、请求字段和响应定义的是接口描述，接收 `*gin.Context` 并调用 Service 的函数，就是我们熟悉的 Handler。

下面按[去年课件的 Web 项目布局](https://github.com/LanshanTeam/Courseware-Backend-Go-2025/blob/main/lesson10/10.md#通用应用目录分层)举例，把本课用到的几个包也标出来。

```text
app/api/
├── main.go              # 这个 Web 服务的启动入口
├── router/              # 注册路由，给路由组挂中间件
└── internal/
    ├── middleware/      # 多个接口共用的认证、日志逻辑
    ├── handler/         # 读取请求，调用业务方法，写响应
    ├── service/         # 定义业务规则，组织读写顺序
    ├── model/           # 数据模型
    ├── dto/             # 请求与响应的数据结构
    └── dao/
        ├── mysql/       # 用户表、帖子表
        └── cache/       # 登录会话、帖子详情缓存
```

##### 路由、请求处理和中间件（api，Handler）

同样是“删帖需要登录”，为什么要打开三个目录？

1. [router](code/v4/router/router.go) 决定哪些请求需要登录。游客能看帖子，发布和删除才挂认证中间件。
2. [middleware](code/v4/middleware/auth.go) 负责验证凭证。验证通过就把用户 ID 存进当前请求，失败就返回 401 并终止处理。
3. [handler](code/v4/handler/post.go) 取出当前用户 ID，再把路径中的帖子 ID 转成数字，交给 Service。收到业务结果后，它负责写回 403、404 或 204。

##### 数据模型、业务模型和 DTO （model）

往届项目会把多种结构体集中放在 `model` 下，再细分用途。读代码时，先看一个结构体的字段由谁决定。

| 常见名称 | 字段由什么决定 | 注册时的例子 |
| --- | --- | --- |
| `entity` 数据实体 | 数据库要保存什么 | 用户编号、用户名、密码哈希、创建和更新时间。本课放在 [model.User](code/v0/model/user.go)。 |
| 业务模型 | 业务规则需要什么信息 | 判断能不能注册时需要知道用户名是否已被占用。这里只用一个 `bool` 就够了，无须额外定义结构体。 |
| `dto` 数据传输对象 | 接口允许传入、返回什么 | [SignUpRequest 和 SignUpResponse](code/v0/dto/user.go) 分开定义，客户端输入密码，注册成功后只拿到 ID 和用户名。 |

##### Service 和 DAO 的分界在哪里？

“删除自己的帖子”最后只执行一条 DELETE，直接把这个需求全写进 DAO 行不行？把这句话拆开看，**谁可以删**和**数据库怎样保证只删到目标记录**是两个问题。

- [Service](code/v5/service/post.go) 先查帖子，比较作者和当前用户的 ID。不是作者就返回 `ErrForbidden`。确定删除成功后，再清理帖子缓存。
- [MySQL DAO](code/v5/dao/mysql/post.go) 把帖子 ID 和作者 ID 一起放进删除条件，执行 SQL，检查执行错误和影响行数。
- [Redis DAO](code/v5/dao/cache/post.go) 知道帖子 ID 对应哪个键，以及怎么从 Redis 删除这个键。

以后如果决定给帖子详情加缓存，为什么已有的 MySQL 查询函数还能继续用？因为“先查缓存，没命中再查数据库”这个顺序由 Service 决定，MySQL DAO 仍然只需要会按 ID 查询。后面从 V4 讲到 V5 时，可以直接对照这两个版本的 `Detail`。

##### 配置、全局对象和工具包

有的项目把共享数据库连接、日志实例放在 `global/`，让业务包直接取用。Demo 的 V0 把共享连接放在 [dao/mysql](code/v0/dao/mysql/mysql.go)，V1 会换一种方式把连接交给 DAO。看到 `global` 时，可以先找出对象在哪里创建、由谁使用。

[config](code/v2/config/config.go) 放读取和校验配置的 Go 代码，[config.yaml](code/v2/config.yaml) 保存配置值。工具包则按用途命名，比如 [password](code/v3/util/password/bcrypt.go) 处理密码，[token](code/v3/util/token/token.go) 签发和校验凭证。至于什么时候允许登录、什么时候撤销会话，仍然由 Service 决定。

<details>
<summary>四、构建、部署和其他常见目录</summary>

| 目录 | 通常放什么 |
| --- | --- |
| `configs/` | 默认配置和示例配置，如 `config.example.yaml`。真实密码和签名密钥不随示例提交。 |
| `scripts/`、`build/` | 前者放构建、测试、安装脚本，后者可放打包文件和持续集成配置。 |
| `deployments/`、`manifest/` | 部署清单，如 `manifest/deploy/docker/` 中的容器配置、`manifest/sql/` 中的初始化脚本。本课直接把 [Dockerfile](code/v6/Dockerfile) 和 [compose.yaml](code/v6/compose.yaml) 放在 V6 根目录。 |
| `init/` | 系统服务启动配置，例如 systemd 的服务单元文件，和 Go 的 `init()` 函数没有直接关系。 |
| `test/` | 跨包测试、测试数据。本课的 [signup_test.go](code/v0/signup_test.go) 直接跟被测代码放在同一个包里。 |
| `docs/`、`examples/` | 接口文档、设计说明、公共库的调用示例。 |
| `tools/`、`third_party/` | 项目辅助工具，以及项目随附的外部工具或资源。 |
| `assets/`、`website/` | 图片等静态资源，以及项目介绍站点的源码。 |
| `githooks/` | 团队共享的 Git 钩子脚本，需要配置后才会运行。 |

采用 Go modules 时，一般可以从 `go.mod` 所在目录直接组织包，没必要为所有 Go 源码再统一套一层 `src/`。

</details>

可以把 [Go 官方模块布局示例](https://go.dev/doc/modules/layout)、[Go 对 internal 的导入规则](https://pkg.go.dev/cmd/go#hdr-Internal_Directories) 和[社区项目布局清单](https://github.com/golang-standards/project-layout) 放在一起对照。回到今天的论坛，我们先只建注册接口需要的几个包。

### 3.7 开发 V0 版本

V0只完成了用户注册业务，先用包级函数把请求走通。对照前面的调用过程，看看每段代码放在哪里。

```text
demo/
├── main.go                 # 初始化数据库、组装路由并启动服务
├── go.mod
├── go.sum
├── router/router.go        # 注册 POST /api/v1/auth/signup
├── handler/user.go         # 接收注册请求，返回 HTTP 响应
├── service/user.go         # 判断能否注册，组织创建用户的步骤
├── dao/mysql/
│   ├── mysql.go            # 初始化数据库连接
│   └── user.go             # 查询、写入用户记录
├── model/user.go           # 用户表对应的结构体
├── dto/user.go             # 注册请求和响应的数据结构
└── util/
    ├── password/bcrypt.go  # 密码哈希与校验
    └── response/response.go # 第二章的统一响应体
```

还有一个 Go 项目里很容易碰到的问题。假如把 `SignUpRequest` 定义在 handler 包里，Handler 要调用 `service.SignUp`，需要导入 service。现在 Service 想用 `handler.SignUpRequest` 作为参数类型，又得把 handler 导入回来。编译时就会看到 `import cycle not allowed`。

把请求结构体移到独立的 dto 包后，handler 和 service 都可以导入 dto，service 也就不需要反过来导入 handler 了。

```text
handler ──→ service ──→ dao/mysql
   │           │
   └──→ dto ←──┘
```

这里的箭头表示 Go 包的导入方向。函数返回结果时，DAO 并不需要导入调用它的 Service。**数据可以沿调用链返回，包依赖不能绕成一个圈。**

实际动手时，我们就从两个结构体文件开始。先确定用户表和注册接口需要哪些字段，再写数据库操作、业务逻辑、HTTP 处理函数，最后把路由接起来。

> 本章关于解耦、分层、封装和 Service、DAO 职责划分的讲解可以参考 [2024 年单体架构实战](https://github.com/LanshanTeam/Courseware-Backend-Go-2024/blob/main/lesson11/单体架构实战.md)和 [2025 年单体架构实战](https://github.com/LanshanTeam/Courseware-Backend-Go-2025/blob/main/lesson10/10.md)。

## 第四章　从零搭建注册接口（V0）

我们已经跟着一条请求从 Handler 走到了数据库。真正开始写项目时，顺序恰好可以倒过来。先确定要保存的数据，接通 MySQL，再把查询和写入交给上层使用。等接口搭好，最后才需要发请求。

### 4.1 先建 Go Module，确定项目的入口

在已经关联好 Git 的演示仓库里，第一步是告诉 Go 这个项目叫什么。下面是从空目录创建时使用的命令。课件里的 [V0](code/v0/) 已经有 go.mod 和 go.sum，运行现成项目时跳过这一步。

```powershell
go mod init example.com/mini-forum
go get github.com/gin-gonic/gin@v1.11.0
go get gorm.io/gorm@v1.31.1 gorm.io/driver/mysql@v1.6.0
go get golang.org/x/crypto/bcrypt@v0.46.0
```

[go.mod](code/v0/go.mod) 的第一行是 `module example.com/mini-forum`。所以 DAO 用到自己写的 User 时，导入路径就是 `example.com/mini-forum/model`。模块路径加上目录名，就能定位到这个包。源码写好后再运行 `go mod tidy`，Go 会按代码中实际的引用整理依赖。

### 4.2 定义用户表，初始化 MySQL

注册时只有两个输入，用户名和密码。再加上后端分配的编号、创建和更新时间，我们就确定了 [User](code/v0/model/user.go) 的五个字段。

```go
type User struct {
    ID           uint   `gorm:"primaryKey"`
    Username     string `gorm:"size:32;uniqueIndex;not null"`
    PasswordHash string `gorm:"size:255;not null" json:"-"`
    CreatedAt    time.Time
    UpdatedAt    time.Time
}
```

这里把字段逐个写出来，建表时一眼就能看到准备存什么。注意两处容易忽略的细节。用户名的唯一性需要数据库兜底。密码列留给 bcrypt 产生的哈希，列长度不能照搬用户输入的密码长度。

接下来准备一个名为 forum 的空数据库。lesson06 已经讲过怎么启动 MySQL，这里直接使用现成的库。没有现成环境时可以用 [V0 启动说明](code/v0/README.md) 里的临时容器。

```go
// main.go 从环境变量读取连接信息，避免把密码写进仓库。
dsn := os.Getenv("FORUM_DSN")
if err := mysql.Init(dsn); err != nil {
    log.Fatal("初始化数据库失败，请检查连接参数和数据库状态")
}
```

[mysql.Init](code/v0/dao/mysql/mysql.go) 里只看三步。`gorm.Open` 建立可复用的数据库句柄，`db.AutoMigrate(&model.User{})` 在已选中的数据库里创建或更新 users 表，初始化成功后把句柄赋给包变量 DB。所有请求都可以复用它。把这件事放在启动阶段，也就能在接收第一条注册请求前发现配置错误。

> [!NOTE]
> 能连上 MySQL 和已有 users 表是两件事。AutoMigrate 可以创建表，但连接串里指定的 forum 数据库要事先存在。

### 4.3 写 DAO

我们从注册需求倒推，可以发现当前只需要两个操作：[dao/mysql/user.go](code/v0/dao/mysql/user.go) 中的 `UserExists` 查用户名，`CreateUser` 写入记录。前者返回两个值，一个回答“查到了吗”，另一个回答“查询成功了吗”。

```go
// 传指针，插入后 GORM 会把新记录的主键写回调用者手里的 user。
func CreateUser(user *model.User) error {
    err := DB.Create(user).Error
    if errors.Is(err, gorm.ErrDuplicatedKey) {
        return ErrDuplicateUsername
    }
    return err
}
```

还记得第三章两个人同时抢一个用户名的情况吗？数据库的唯一索引会拒绝其中一次写入。初始化时开启了 TranslateError，这里才能用 GORM 的重复键错误识别冲突。接口最后应该提示重名，而不是让用户以为服务器坏了。

```mermaid
sequenceDiagram
    participant A as 注册请求 A
    participant DB as MySQL 用户表
    participant B as 注册请求 B
    A->>DB: 查询用户名 Claran
    DB-->>A: 未找到
    B->>DB: 查询用户名 Claran
    DB-->>B: 未找到
    Note over A,B: 两次查重都通过了，此时还没有写入
    A->>DB: 插入 Claran
    DB-->>A: 写入成功
    B->>DB: 插入 Claran
    DB-->>B: 唯一索引拒绝重复写入
```

*这是两次请求可能交错执行的一种顺序。A 先写入，接口返回 201。B 虽然也通过了查重，写入时仍会遇到冲突，接口返回 409。*

### 4.4 在 Service 编排业务

[service.SignUp](code/v0/service/user.go) 收到的是 [SignUpRequest](code/v0/dto/user.go)。先查重，再处理密码，最后把准备好的 User 交给 DAO。先查重可以避免为一个已经被占用的名字再计算一次哈希。

```go
hash, err := password.Hash(req.Password)
if err != nil {
    return dto.SignUpResponse{}, fmt.Errorf("hash password: %w", err)
}
user := model.User{Username: req.Username, PasswordHash: hash}
```

[密码工具包](code/v0/util/password/bcrypt.go) 对外只提供两个操作。注册时调用 Hash，登录时调用 Compare 验证输入。验证时不需要把哈希还原成原密码，也不要重新生成一份哈希再比较字符串。

写入成功后，`user.ID` 已经有值了。Service 取出 ID 和用户名，构造 SignUpResponse 返回。这也是为什么 DAO 接收指针，而前端最终只会看到两个字段。

### 4.5 约定响应，写 Handler
我们写两个统一响应方法来返回Success与fail两种情况的响应

[统一响应工具](code/v0/util/response/response.go) 把第二章的格式封装成两个函数。成功时由传入的数据推断泛型 T，失败时不携带业务数据。

```go
// 注册成功时 T 是 dto.SignUpResponse，Code 的零值就是约定的成功码 0。
func Success[T any](c *gin.Context, status int, data T) {
    c.JSON(status, Response[T]{Message: "success", Data: data})
}

func Fail(c *gin.Context, status, code int, message string) {
    c.JSON(status, Response[any]{Code: code, Message: message})
}
```

有了这两个函数，[Handler](code/v0/handler/user.go) 只需要确定该走哪条分支。比如输入的用户名是 ab，Gin 在绑定时就能发现长度不够。

```go
// dto.SignUpRequest 中的字段
Username string `json:"username" binding:"required,min=3,max=32"`
```

`c.ShouldBindJSON(&req)` 把请求中的 username 写入 req.Username，再按 binding 的要求校验。我们还拒绝首尾带空白的用户名。密码最短长度按字符数检查，bcrypt 的上限则是 72 **字节**，含中文时这两个数很可能不同。

通过校验后才调用 Service。用户名已被占用就返回 409，其他内部错误只向前端返回通用提示。每个失败分支写完响应都要 return，否则 Go 会继续执行函数后面的代码。

### 4.6 用路由组把入口接上

现在注册逻辑写好了，还差一步，Gin 怎么知道该把请求交给谁？

```go
r := gin.Default()                   // 默认启用请求日志和 Recovery 中间件
api := r.Group("/api/v1")           // 整个 API 的公共前缀
auth := api.Group("/auth")          // 账号与登录相关的路由
auth.POST("/signup", handler.SignUp) // 把方法和完整路径绑定到处理函数
```

把三个路径片段拼起来就是 `POST /api/v1/auth/signup`。后面增加登录时，只需要在 auth 下再注册一个 POST。帖子模块则从 api 下面另开一个组。路由组还可以统一挂载中间件，后面会用它区分公开和需要登录的接口。

[main.go](code/v0/main.go) 的最后一步是调用 `router.Init().Run("127.0.0.1:8080")`。至此，表、业务逻辑、处理函数和路由都已经就位。

### 4.7 启动服务，用三次请求验证注册

按 [V0 启动说明](code/v0/README.md)设置好数据库连接，在 V0 目录的两个终端依次执行。

```powershell
# 终端一，保持运行
go run .
```

```powershell
# 终端二，模拟前端发出三次真实的 HTTP 请求
go run ./demo
```

[演示程序](code/v0/demo/main.go) 每轮使用一个新用户名。我们只改变一个条件，就能看到请求分别在哪一层结束。

![注册请求依次经过 Handler、Service 和 DAO，参数错误返回 400，用户名冲突返回 409，成功则回填用户 ID](images/layers.svg)

| 发送的内容 | HTTP 结果 | 到数据库里能看到什么 |
| --- | --- | --- |
| 第一次注册 | 201 Created | 新增一行，返回自增 ID |
| 重复上一次请求 | 409 Conflict | 查到了已有用户，没有新增记录 |
| 换成两字符的用户名 | 400 Bad Request | 输入不合格，没有执行查询 |

<details>
<summary>对照三条响应正文（已简化用户名和编号）</summary>

```json
{"code":0,"message":"success","data":{"id":7,"username":"lan_123"}}
```

```json
{"code":10004,"message":"用户名已被占用","data":null}
```

```json
{"code":10003,"message":"用户名需 3～32 个字符且首尾无空白，密码至少 8 个字符且不超过 72 字节","data":null}
```

</details>

这个阶段可以提交 `feat: implement user signup`，用 `v0` 标记。在独立演示仓库的 VS Code 源代码管理面板提交后，按 Ctrl+Shift+P，搜索 `Git: Create Tag`，按提示为当前提交创建名为 `v0` 的标签。标签给这次提交起了个方便回看的名字。还有个问题留给下一版：从 `CreateUser(user)` 的参数里，我们能看出它用的是哪个数据库连接吗？

## 第五章　依赖注入与v1开发

![咖啡师自己组装机器忙得满头大汗，店长递来装好的咖啡机之后，咖啡师就能专心做咖啡了。](images/coffee-injection.png)

*店长把准备好的咖啡机交给咖啡师。换到我们的代码里，谁准备数据库连接，谁拿着它去查用户？*

### 5.1 先改一个函数

假设我们准备了一套新的演示库，想让注册功能对它做一次验证。V0 的 CreateUser 直接访问包里的 DB，切换数据库就得改这个共享变量。更直接的做法是把数据库连接交给调用者决定。

```go
type UserDAO struct {
    db *gorm.DB
}

func NewUserDAO(db *gorm.DB) *UserDAO {
    return &UserDAO{db: db}
}
```

原来写作 `DB.Create(user)` 的位置，现在写成 `d.db.Create(user)`，其中 d 是方法的接收者。每个 UserDAO 都知道自己应该用哪一个数据库。同一个连接仍然可以给很多次请求复用。

### 5.2 再把各层组装起来

Service 需要一个能读写用户的 DAO，Handler 需要一个能注册用户的 Service。沿着这个关系向上写，程序启动时就能把它们组装好。

```go
// db 已经初始化完成。每一步都把下一层需要的对象交给它。
users := mysql.NewUserDAO(db)
svc := service.NewUserService(users)
h := handler.NewUserHandler(svc)
auth.POST("/signup", h.SignUp)
```

![启动时按 UserDAO、UserService、UserHandler 的顺序构造，请求时按相反方向调用](images/inject.svg)

这里用到的都是第二节课讲过的结构体、指针、函数和方法。对象需要什么，由外面创建好再传进来，这就是构造函数注入。先用具体类型就够了。

怎么确认这次重构没有改坏注册？还用 V0 那三次请求。返回值仍然应该依次是 201、409 和 400。Git 中把这次修改记成 `refactor: inject user dependencies`，回看差异时重点看 DB 从哪里来、注册规则有没有变化。

## 第六章　集成 Viper 与 Zap（V2 开发）

### 6.1 什么是开发环境、测试环境和生产环境？

我们在自己电脑上把论坛跑了起来，随手注册十个账号，发现用户名写错了，清掉演示库再来一次就行。如果现在全校同学都在用这个论坛，你还敢这么干吗？

同一份 Go 代码，可以在不同的地方运行，连接不同的数据库，服务不同的人。**程序运行时用到的配置、依赖、数据和运行条件，合在一起构成了它的运行环境。** 按用途来分，大家经常会听到下面几个名字。

![同一个论坛的三种运行环境。DEV 里开发者修改模型，TEST 里测试人员检查功能，PROD 里同学们正在使用真实服务。](images/environments.png)

| 环境 | 谁在用？ | 拿注册接口举个例子 |
| --- | --- | --- |
| 开发环境（Development，常写作 dev） | 正在写代码的开发者 | 在自己电脑上改校验规则，连本地演示库，随时重启观察结果。 |
| 测试环境（Testing，常写作 test） | 测试人员、开发者或自动化测试程序 | 在独立测试库里反复提交相同用户名，确认第二次稳定返回 409。 |
| 生产环境（Production，常写作 prod，也叫线上环境） | 真正使用产品的用户 | 同学注册的是真实账号。排查问题时要保护他们的数据，尽量避免影响其他请求。 |

**把服务放进 Docker 就算上线了吗？** 还记得 V0 在本机用容器启动的 MySQL 吗？它装的是我们随时可以重建的演示数据，依然属于开发环境。判断环境要看这套服务给谁用、连着哪份数据，单看它跑在电脑还是服务器上很难判断。

我们一般希望同一份程序换一套配置就能在另一个环境运行。例如开发时连本地数据库，测试时换成测试库，连接地址通过 `FORUM_DSN` 传进去。除了数据库地址，还有一个经常随环境变化的设置，就是程序运行时要记录多少信息。

### 6.2 什么是日志，为什么需要它？

**日志（Log）是程序运行过程中留下的事件记录。** 平时调试时写一句 `fmt.Println("开始查询用户名")`，就是在手动记录一件事。它可以出现在终端，也可以写入文件，或者交给专门的系统收集。

在开发环境里，自己点一次注册，盯着终端看就行。到了线上，晚上十点收到一句“学长，我下午注册失败了”，此时再给代码打断点，也看不到下午那次请求了。

![Gopher 侦探拿到请求编号 A7，找到同一编号的日志，再去检查数据库连接。](images/log-detective.png)

*凭编号 `A7` 能找到这次请求的记录。至于连接为什么失败，还得像侦探一样去核实。*

假设当时程序留下了这三条记录，先用方便阅读的形式展示。

```text
15:20:01  请求 A7  收到 POST /api/v1/auth/signup
15:20:01  请求 A7  查询用户名时数据库连接被拒绝
15:20:01  请求 A7  返回 HTTP 500
```

对用户来说，页面上显示“注册失败，请稍后重试”就够了。对我们来说，第二行尤其有用。它告诉我们程序还没走到保存用户那一步。再有其他人同时注册，靠同一条请求的编号，就可以把属于它的几行记录找出来。

现在问题来了。如果每次请求经过一个函数都打印一句话，一天下来，真正想找的那一行还看得见吗？

### 6.3 什么是日志等级？

日志等级（Log Level）用来标明**一条记录有多重要、需要我们多关注**。写代码的人给每条日志选一个等级，运行程序时再设置一个最低输出等级。这是两个不同的决定。

先看论坛中最常用的四个等级，按从低到高排列。

| 等级 | 什么时候记 | 论坛中的例子 |
| --- | --- | --- |
| `Debug` 调试 | 为了看清程序走到了哪一步 | 请求刚进入中间件，分配了请求编号。 |
| `Info` 信息 | 正常运行时也值得保留的事件 | 服务开始监听端口，或某次请求已经处理完毕。 |
| `Warn` 警告 | 出现异常，但当前操作还有办法继续 | 读取帖子缓存失败，还可以去 MySQL 查询。 |
| `Error` 错误 | 操作因为内部故障没能完成 | 注册时数据库连接失败，无法判断用户名是否重复。 |

假设这四条日志都执行到了，最终哪些会出现在终端里？

| 最低输出等级 | Debug | Info | Warn | Error |
| --- | :---: | :---: | :---: | :---: |
| `debug` | ✓ | ✓ | ✓ | ✓ |
| `info` | — | ✓ | ✓ | ✓ |
| `warn` | — | — | ✓ | ✓ |
| `error` | — | — | — | ✓ |

所以平常说“把日志开到 Debug”，意思是把输出门槛调低，让原先被过滤掉的调试细节也能看到。**调到 Error 反而会看到更少的日志。** 已经过滤掉的记录也不会因为后来调低门槛而重新出现。

开发时我们常常想知道每一步有没有执行，可以从 Debug 开始。在线上，日常关注服务有没有启动、请求最终返回了什么，可以先保留 Info 及以上的日志，需要排查时再临时打开 Debug。具体选哪一级，取决于希望保留哪些信息。

> [!NOTE]
> 日志等级和 HTTP 状态码回答的是两个问题。前者说明这条记录需要多少关注，后者告诉客户端这次请求的结果。用户名重复返回 409，程序按预期拦住了重复注册，照样可以用 Info 记下这次请求。

### 6.4 认识 Zap，写第一条结构化日志

[去年课件](https://github.com/LanshanTeam/Courseware-Backend-Go-2025/blob/main/lesson10/10.md#logger日志管理)提到了 Go 的日志库 Zap。前面我们已经决定了哪些事值得记、要用什么等级。接下来让 Zap 帮我们把这些记录按统一格式输出。

先认识三个词。

- **Logger（日志记录器）** 是代码中负责写日志的对象。要记一条普通信息，就调用它的 `Info` 方法。
- **字段（Field）** 是跟这件事有关的一项数据，比如请求方法 `POST`、返回状态 `409`。
- **结构化日志** 把这些数据分别存到有名字的字段里，方便按字段搜索。JSON 就是常见的输出格式。

创建 Logger 时，Zap 准备了两套常用的默认设置。现在再看函数名里的 Development 和 Production，应该就很眼熟了。

| 快捷创建方法 | 默认最低等级 | 默认输出格式 | 适合怎么读 |
| --- | --- | --- | --- |
| `zap.NewDevelopment()` | Debug | 按列排列的控制台文本 | 开发时直接看终端 |
| `zap.NewProduction()` | Info | 每条记录一个 JSON 对象 | 按字段检索和统计 |

**在自己电脑上能不能调用 `zap.NewProduction()`？** 当然可以。它只帮我们选了一套日志默认值，不会把数据库切到线上，也不会替我们部署服务。为了看清每个字段，本地演示也用这套 JSON 配置。

```go
// 在一个已有的 Go 模块里可以用 go get go.uber.org/zap 引入。
// V2 的 go.mod 已经包含这个依赖。
package main

import (
    "log"

    "go.uber.org/zap"
)

func main() {
    logger, err := zap.NewProduction() // 使用预设的 JSON 日志配置
    if err != nil {
        log.Fatal(err)
    }
    defer logger.Sync() // 退出前尝试刷新缓冲中的日志

    logger.Info("http.request",
        zap.String("method", "POST"),
        zap.String("route", "/api/v1/auth/signup"),
        zap.Int("status", 409),
    )
}
```

这次先把状态码写死，模拟一次重名注册。省略时间和文件位置，输出里可以看到这些字段。

```json
{"level":"info","msg":"http.request","method":"POST","route":"/api/v1/auth/signup","status":409}
```

`Info` 选择日志级别，`"http.request"` 是事件名。`zap.String` 把字段值写成字符串，`zap.Int` 让 409 保持数字类型。以后想统计注册冲突的次数，就能按 `route` 和 `status` 找记录，无须从一句中文提示里拆数字。

<details>
<summary>为什么有的项目写 logger.Info，有的写 sugar.Infof？</summary>

Zap 提供两种常用的写法。先看同一个事件怎样表达。

```go
logger.Info("forum.start", zap.String("addr", addr))

sugar := logger.Sugar()
sugar.Infow("forum.start", "addr", addr)
sugar.Infof("论坛启动，监听 %s", addr)
```

前两行日志都保留独立的 `addr` 字段。最后一种把地址拼进消息，读起来很自然，但没法直接按 `addr` 字段筛选。这三种写法选一种即可。课堂项目使用第一种，写代码时能直接看出字段类型。

</details>

### 6.5 用 Viper 读配置，把 Logger 接到项目里

Viper 是一个读取配置的 Go 库。我们把监听地址和日志等级写在文件里，让程序启动时读取。后面要从 Info 换到 Debug，就不用改 Go 源码了。打开 [V2 的配置文件](code/v2/config.yaml)，会看到下面的内容。

```yaml
server:
  addr: "127.0.0.1:8080"
log:
  level: info
```

在 Viper 里，`log.level` 表示 `log` 下面的 `level`。项目还把它绑定到了环境变量 `LOG_LEVEL`。如果文件里写的是 `info`，启动时环境变量给的是 `debug`，这次生效的就是 `debug`。

现在把刚才写死的 409 换成真实响应。打开 [V2 的入口](code/v2/main.go)，先看启动顺序。`config.Load()` 用 Viper 读取 [config.yaml](code/v2/config.yaml) 和环境变量。拿到日志级别后，`logger.Init(cfg.Level)` 创建 Logger。接下来才连接数据库、注册路由。读配置时如果出了错，Logger 还没有创建，所以入口用标准库 `log` 报告启动错误。

[初始化函数](code/v2/util/logger/logger.go)把刚才一步完成的创建过程拆开了。`NewProduction()` 直接返回 Logger，`NewProductionConfig()` 先把默认设置交给我们。我们可以替换最低等级和输出位置，再调用 `Build()` 创建 Logger。两套预设默认都写到标准错误流 `stderr`，本项目把应用日志改到标准输出流 `stdout`。在终端里两种输出都能看到，交给其他程序收集时可以分别处理。

```go
cfg := zap.NewProductionConfig()       // 从一套 JSON 日志配置开始
cfg.Level = level                      // 允许哪些级别的日志输出
cfg.OutputPaths = []string{"stdout"}   // 本机看终端，部署后看容器日志
l, err := cfg.Build()                  // 根据配置创建 Logger
if err != nil {
    return nil, err
}
zap.ReplaceGlobals(l)                  // 后面可以通过 zap.L() 取得它
```

`Build()` 返回的 `l` 就是入口里调用 `l.Info("forum.start", ...)` 的那个 Logger。`zap.ReplaceGlobals(l)` 把它设为全局实例，其他包调用 `zap.L()` 就能取到它。这样请求进来时不用重复创建 Logger。

再把之前讲过的洋葱模型拿出来。下面节选自[访问日志中间件](code/v2/middleware/log.go)，`id` 是进入中间件时生成的请求编号。

```go
c.Set("request_id", id)       // 让后面的 Handler 能取到编号
c.Header("X-Request-ID", id)  // 客户端也能从响应头拿到它
zap.L().Debug("http.start", zap.String("request_id", id))

c.Next() // 先让注册函数完成参数校验、业务处理和响应

zap.L().Info("http.request",
    zap.String("request_id", id),
    zap.String("method", c.Request.Method),
    zap.String("route", c.FullPath()),
    zap.Int("status", c.Writer.Status()), // 到这里才知道最终返回了什么
)
```

V2 的 [router.Init](code/v2/router/router.go) 从 `gin.Default()` 换成了 `gin.New()`，再手动挂上访问日志和 `gin.Recovery()`。这样同一条请求就不会同时打印一条 Gin 默认访问日志和一条我们写的访问日志。

> 日常请求失败时别用 `Fatal`。Zap 的 `Error` 记录错误后允许程序继续运行，`Fatal` 写完日志会退出整个进程。一个用户注册失败，其他用户的请求还要继续处理。

### 6.6 顺着请求编号找到原因

[注册 Handler](code/v2/handler/user.go) 对已知的用户名冲突返回 409。遇到其他错误时，下面几行把同一次失败分别讲给了两个人听。

```go
if err != nil {
    // 写给开发者，保留出错的操作和原因。
    zap.L().Error("signup.failed",
        zap.String("request_id", c.GetString("request_id")),
        zap.Error(err),
    )
    // 写给调用者，统一响应工具会把请求编号一起带回去。
    response.Fail(c, http.StatusInternalServerError, 50001, "注册失败")
    return
}
```

`zap.Error(err)` 会把错误文本放到 `error` 字段。它不会帮我们把错误返回给客户端。由于 Handler 先执行，终端里通常先看到 `signup.failed`，等 `c.Next()` 返回，才看到 `http.request`。下面把连接失败时的输出简化一下。

![同一请求编号连接客户端的 500 响应、访问日志与注册错误日志](images/request-id.svg)

假设同学把编号 `a82f7b103d991ce4` 发过来。先按编号找到 `http.request`，确认是注册返回了 500。再找同一编号的 `signup.failed`，重点读 `error` 字段。

```text
check username: dial tcp 127.0.0.1:13306: connect: connection refused
```

- **check username** 来自 [Service](code/v2/service/user.go) 的 `fmt.Errorf("check username: %w", err)`。注册还停在查重，密码哈希和新增用户都没执行。
- **127.0.0.1:13306** 是当时实际连接的地址。先对照 `FORUM_DSN` 和 MySQL 的端口映射。
- **connection refused** 表示连接被拒绝。地址写错、服务还没启动都可能出现这个结果。核实后再注册一次，看响应能否回到 201。

错误沿调用链返回就够了。DAO 返回查询错误，Service 用 `%w` 补上当时在做什么，Handler 用 `errors.Is` 判断已知错误，对意外故障记录一次详细原因。`zap.Error(err)` 只负责记录，函数后面仍要写响应并 `return`。

> [!IMPORTANT]
> 客户端收到 HTTP 状态码、业务码、可读提示和请求编号。内部地址和底层报错留给后端排查。密码、完整令牌、连接串和整段请求正文都不要写进日志。

### 6.7 用 Viper 热更新日志级别

程序启动后，修改配置文件，运行中的程序能跟着改变行为，这就叫**配置热更新**。文件保存到磁盘只是第一步，程序还得察觉变化、重新读取并应用新值。我们用刚才的日志等级观察这个过程。

![info 和 debug 配置下访问同一条路由，输出的日志有什么区别](images/zap-level.svg)

按 [V2 启动说明](code/v2/README.md)运行程序，保持服务端终端可见。演示前确认没有设置 `LOG_LEVEL`，因为环境变量的优先级高于文件。

1. 先用 `curl.exe -i http://127.0.0.1:8080/ping` 发一次请求。默认 `info` 级别下能看到 `http.request`。
2. 把 [config.yaml](code/v2/config.yaml) 的 `level: info` 改成 `level: debug` 并保存。再发一次，新请求会产生 `http.start` 和 `http.request` 两条日志，它们共用这一次的请求编号。
3. 把级别改回 `info`。再访问一次，确认只保留完成记录。

这个变化靠两处代码配合。[Viper](code/v2/config/config.go) 的 `WatchConfig()` 监听文件，回调解析新级别，成功后调用 `cfg.Level.SetLevel(level)`。Logger 和配置共享一个 `zap.AtomicLevel`，所以已经创建的 Logger 也能读到新值。级别写错时沿用上一次有效值。

**这里仅热更新日志级别。** 修改监听地址并不会让已经打开的端口跟着变化，数据库连接同样需要重启后重新建立。

<details>
<summary>拓展阅读 · 想把日志同时写到文件和终端怎么办？</summary>

先想清楚每份日志给谁看、要保留哪些级别，再决定如何组织输出。我的笔记 [Zap 与 Viper](https://www.claran-blog.work/posts/go-viper-zap/) 里有输出格式、日志双写和文件管理的例子。本项目把应用日志写到标准输出，后面放进容器也能直接查看。还可以查阅 [Zap 的 Logger 和 SugaredLogger 用法](https://pkg.go.dev/go.uber.org/zap)。

</details>

## 第七章　补全用户认证与其他方法（V3、V4开发）

### 7.1 JWT集成

注册已经把密码哈希存进 users 表。登录时先按用户名查出用户，再调用 `password.Compare(user.PasswordHash, req.Password)`。账号不存在或密码不对，对外统一提示“用户名或密码错误”。如果是数据库连接失败，就保留内部错误，不能把这种故障解释成用户输错密码。

通过验证只是第一步。下次发帖时，总不能让用户再填一遍密码。于是登录成功后，服务端发给客户端两种用途不同的凭证。

| 凭证 | 什么时候用 | 本课的设计 |
| --- | --- | --- |
| Access Token | 访问需要登录的业务接口 | 短期 JWT，例如 15 分钟，包含用户 ID 和过期时间 |
| Refresh Token | 访问凭证过期后续期，或退出当前会话 | 随机生成，例如 7 天，Redis 中保存摘要对应的用户信息 |

把 [JWT 的签发与校验](code/v3/util/token/token.go) 和 [登录流程](code/v3/service/auth.go) 放到一起看。JWT 用两个点分隔头部、载荷和签名。头部说明所用算法，载荷里有身份和过期时间，签名用来校验内容有没有被篡改。这里只记住一件事，能解码出用户编号不代表这个编号可信。验证预期签名算法、签名、有效期和相关声明都通过后，后端才能采用其中的身份。密码等敏感信息不能放进载荷。

### 7.2 为什么退出之后，有些请求还会成功？

![登录发出 A1 和 R1，刷新轮换为 A2 和 R2，退出后 R2 失效](images/session.svg)

按时间顺序跟一次登录。小蓝拿到 A1 和 R1，用 A1 发帖。A1 过期后，他把 R1 发给 `POST /api/v1/auth/refresh`，服务端校验刷新会话，换发 A2 和 R2。旧的 R1 已经用过，再交一次就应被拒绝。

在 Redis 里，检查并消费旧值、登记新值需要原子地完成，否则同时发来的两个刷新请求可能都读到有效的 R1。具体 Redis 操作收进 [dao/cache](code/v3/dao/cache/token.go)，Service 决定何时轮换和撤销。

退出时，`POST /api/v1/auth/logout` 撤销 R2 对应的刷新会话。此时再用 R2 续期会失败。如果业务接口只在本地校验短期 JWT，A2 在到期前仍可能通过。**“不能再续期”和“现有凭证立刻失效”是两件事。** 这也是本例给访问凭证设置较短有效期的原因。

### 7.3 把认证接到路由上

现在开始写帖子模块。论坛允许游客浏览，只有发布和删除需要登录。我们沿用 V0 的路由组，把公开路由和受保护路由分开。

```go
posts := api.Group("/posts")
posts.GET("", postHandler.List)
posts.GET("/:id", postHandler.Detail)

// 只有挂在这个子组下的请求才需要先验证身份。
private := posts.Group("", authMiddleware)
private.POST("", postHandler.Create)
private.DELETE("/:id", postHandler.Delete)
```

中间件做的事可以缩成下面几行。这里的 verifyBearer 代表前面讲过的令牌校验逻辑。

```go
id, err := verifyBearer(c.GetHeader("Authorization"))
if err != nil {
    response.Fail(c, http.StatusUnauthorized, 10005, "请重新登录")
    c.Abort() // 终止后续处理链
    return    // 退出当前中间件函数
}
c.Set("user_id", id) // 此次请求后面的 Handler 可以取到验证过的身份
c.Next()
```

这就是lesson05 讲的洋葱模型。验证失败时不会进入发帖函数，外层日志中间件依然可以记录这次 401。验证通过后，Handler 从当前请求取出用户 ID，把它与标题、正文一起交给 Service。即使有人在 JSON 中另填一个 author_id，也不能替换这个身份。

### 7.4 复用注册时的开发顺序写帖子

先确定 posts 表需要的字段。id 标识帖子，author_id 指向用户，title 和 content 来自请求，created_at 用来排序。V0 里一个用户只有一条用户记录，现在同一个 author_id 可以对应多篇帖子。

接下来把四个操作放到原有三层中。表里的每一行都可以从右往左读，先确定 DAO 提供什么能力，再决定业务规则，最后接 HTTP 参数。

| 接口 | Handler | Service | MySQL DAO |
| --- | --- | --- | --- |
| 发布 | 绑定标题、正文，取登录身份 | 去掉首尾空白，拒绝空标题和空正文，填作者 | Create 写入，回填 ID |
| 列表 | 读 page、page_size，校验范围 | 决定排序和分页规则 | Order、Offset、Limit、Find |
| 详情 | 把路径 id 转成正整数 | 区分不存在和查询失败 | First 按主键查询 |
| 删除 | 取帖子 ID 和用户 ID | 确认作者身份后才删除 | 带作者条件删除并检查影响行数 |

**列表和详情的区别。** 当前实现直接返回帖子数组，每项都带正文，首页可以只展示标题和作者。详情接口按 ID 返回单个对象。 请求第 2 页、每页 10 条，就跳过前 10 条。排序时加上 id，避免两篇帖子发布时间相同时顺序不稳定。

```go
offset := (page - 1) * size // page 和 size 已经校验过
err := db.Order("created_at DESC, id DESC").
    Offset(offset).Limit(size).Find(&posts).Error
```

列表没查到数据，返回 200 和空数组。请求特定帖子时，DAO 可以通过 `errors.Is(err, gorm.ErrRecordNotFound)` 识别记录不存在，Handler 再映射成 404。查询超时不能走同一个分支。

**删除权限的区别。** 甲发帖，乙登录后拿着合法的 JWT 请求删除。中间件已经认出了乙，但 Service 发现帖子作者是甲，于是返回 403。甲本人请求时，DAO 再把两个条件都写进删除语句。

```go
result := db.Where("id = ? AND author_id = ?", postID, userID).Delete(&model.Post{})
// 先检查 result.Error，再看 result.RowsAffected 是否为 1。
```

只有语句成功且确实删到目标记录，才返回 204。至此，上面约定的八个接口就有了各自的实现位置。

### 7.5 跟着同一篇帖子看删除的四种结果

[请求演示](code/v4/demo/main.go)让甲发一篇帖子，接下来只换凭证。图中的 7 代表刚创建的帖子编号。假设数据库正常，路径参数也正确，看看每一次请求走到了哪一步。

```mermaid
sequenceDiagram
    participant C as 客户端
    participant M as 认证中间件
    participant H as Handler
    participant S as Service
    participant D as MySQL DAO
    C->>M: DELETE /api/v1/posts/7
    alt 未带有效凭证
        M-->>C: 401 请重新登录
    else 凭证有效
        M->>H: 传递已验证的用户 ID
        H->>S: 删除帖子 7，附当前用户 ID
        S->>D: 查询帖子 7
        D-->>S: 帖子或不存在的结果
        alt 已经没有这篇帖子
            S-->>H: ErrNoPost
            H-->>C: 404
        else 乙尝试删除甲的帖子
            S-->>H: ErrForbidden
            H-->>C: 403
        else 甲删除自己的帖子
            S->>D: 按帖子 ID 和作者 ID 删除
            D-->>S: 影响一行
            S-->>H: 成功
            H-->>C: 204
        end
    end
```

对照[认证中间件](code/v4/middleware/auth.go)、[帖子 Service](code/v4/service/post.go) 和 [DAO](code/v4/dao/mysql/post.go)，可以看到三个不同的问题。**凭证是谁的？帖子是谁的？数据库实际删到了几行？** 这三个问题分开处理，才知道拒绝请求的理由是什么。

> 演示程序实际发出三次 DELETE，依次得到 401、403、204。最后用 GET 确认帖子已消失，得到 404。此时如果甲再删一次，就会走图中的 404 分支。

## 第八章　集成Redis（V5开发）

### 8.1 只给详情加缓存

假设首页有一篇很热门的招新帖，一百个人点进去，查的都是同一个 ID。给它设计一个键 `post:v1:7`，缓存这篇帖子 5 分钟。

列表先保留数据库查询。它有不同页码和页大小，新发一篇帖子还可能改变很多页的内容。先缓存详情，我们只需要关心一个 ID 对应的一个键。

![第一次读回源，第二次读命中，删除后再读为 404](images/cache.svg)

### 8.2 把lesson07 的旁路缓存写进 Service

回顾[旁路缓存的读写顺序](../lesson07/lesson07.md#L254)。在 [dao/cache](code/v5/dao/cache/post.go) 中封装 `GetPost`、`SetPost`、`DeletePost`，包内处理 JSON 序列化，dao/mysql 仍然只负责查表。Service 把两个包组合起来。下面用伪代码标出每个分支。

```text
读取帖子详情(id)
    查 Redis
    命中          → 直接返回帖子
    键不存在      → 记一次 miss，继续查数据库
    Redis 读失败  → 记录警告，继续查数据库

    查 MySQL
    没有记录      → 返回帖子不存在
    数据库故障    → 向上返回错误
    查到帖子      → 写入缓存并设置过期时间
    即使回填失败，也把已经查到的帖子返回给用户
```

删除时先检查权限，确认数据库删除成功，再清掉对应的缓存。若缓存删除失败，短期内仍可能读到旧值。日志需要带上帖子 ID，过期时间也不能省略。刚才的三次顺序请求只能验证这条正常路径。

### 8.3 同一个 Redis，故障时为什么有两种处理方式？

缓存中没有帖子，MySQL 仍然能告诉我们这篇帖子是否存在。刷新会话则不同，Redis 正是判断 R2 还能不能使用的依据。Redis 故障时，服务端不能直接放行，也不能断言用户的令牌无效。此时返回 503，等依赖恢复后再尝试。

## 第九章　用docker打包服务（V6开发）

### 9.1 先处理两个容易写错的地址

现在论坛在自己的电脑上可以运行，换一台机器时，最容易出问题的是配置。回看lesson08 的 Compose，今天在 Web 和数据库之外再加一个 Redis。

| 谁在访问谁 | 从宿主机开发时 | 三个服务在同一 Compose 网络时 |
| --- | --- | --- |
| 浏览器访问论坛 | 127.0.0.1:8080 | 127.0.0.1:8080，通过端口映射 |
| 应用访问 MySQL | 127.0.0.1:13306（V0 示例） | mysql:3306 |
| 应用访问 Redis | 本机映射的 Redis 端口 | redis:6379 |

V0 的 Go 程序监听 127.0.0.1。搬进容器后，这个地址只指向应用容器自身。部署版要通过配置让 Go 监听 `:8080`，宿主机只把端口发布到本机。数据库和 Redis 则使用 Compose 的服务名互相寻址，无须把它们也暴露到宿主机。

### 9.2 把构建和运行分开看

Dockerfile 中，先复制 go.mod 和 go.sum 下载依赖，再复制源码执行 `go build -o /out/forum .`。这样只改一行业务代码时，依赖层通常还能复用。注意最后的点代表编译根目录的 main 包。demo 也有一个 main 函数，它是用来发送请求的客户端，不能当成论坛服务启动。

Compose 中，应用接收数据库、Redis 地址和密钥配置。MySQL 把数据目录挂载到数据卷。容器进程刚启动时，MySQL 可能还在建库，要等健康检查通过再启动应用。把这些条件说清楚，下一步就可以借助 AI 生成配置，并对照实际效果检查它。

### 9.3 从宿主机追到容器里的数据库

```mermaid
flowchart LR
    subgraph N["Compose 内部网络"]
        A["app · Go 单体应用"] -->|"mysql:3306"| M[("MySQL")]
        A -->|"redis:6379"| R[("Redis")]
    end
    C["本机浏览器或 demo"] -->|"127.0.0.1:8080"| A
    M --- V[("mysql-data 数据卷")]
```

图里有三个容器，为什么仍叫单体？看 `app` 里面的业务代码，注册、登录和帖子依然编译在同一个 Go 程序里，随同一个镜像发布。MySQL 和 Redis 给这个程序提供数据存储。

按 [V6 说明](code/v6/README.md)准备本地 `.env`，再在 `code/v6` 执行下面的命令。对照 [Dockerfile](code/v6/Dockerfile) 看第二个 `FROM`，运行镜像只从构建阶段取出编译好的程序，再带上配置文件。

```powershell
docker compose up -d --build --wait
docker compose ps
go run ./demo
docker compose logs app
docker compose down
```

**怎么判断演示成功了？** `ps` 显示服务健康后，先对照客户端和服务端。客户端两次读取同一篇帖子都是 200，服务端却先出现 `post.cache_miss`，再出现 `post.cache_hit`。作者删除之后重新查询，日志再次显示未命中，客户端收到 404。最后一条命令停止并移除这组容器，保留 MySQL 命名卷。

## 第十章　AI与Vibe Coding

### 10.1 在学习时不要过度依赖 AI

写到这里，论坛已经能注册、登录、发帖、看帖和删帖了。坦白说，如果今天让我重新做一遍这个小项目，我也会用 AI。那为什么刚才还要花那么久，跟着一个注册请求从 Handler 一直看到数据库？

大家可能听过 **Vibe Coding（氛围编程）**。你用自然语言描述想要的效果，让 AI 写代码，运行一下，发现不对再把现象告诉它，反复调整到满意。这个过程中，你可能还没看过它改了哪些文件，页面就已经能用了。用 AI 帮忙解释一个函数、检查自己的实现，也属于 AI 辅助开发，但你对代码的理解和参与程度会很不一样。

做原型时，能很快看见效果很有吸引力。可现在我们恰好要学的，就是它能帮忙跳过的那几步。比如“怎样区分没查到和查询失败”“为什么删帖还得查作者”。这些判断如果全交给它做，代码越快写完，自己动脑的机会反倒越少。

### 10.2 产出 ≠ 学会

为什么我们在学习时不要过度依赖AI与Vibe Coding？

因为Vibe Coding把“产出”拉得很快，快到你不知道你的产出是不是在你的能力范围内的。因此，可能就会出现这种情况：有的同学端上来了一份完整的项目，在答辩的时候却支支吾吾，说不出个所以然——他根本不知道自己的项目技术，这就是有产出但没学会

![答辩三格漫画。AI 帮忙完成了项目，老师追问时同学一时语塞，弄懂代码后终于能自己画出流程。](images/ai-defense.png)

*假如答辩老师指着论坛问：“我已经登录了，为什么还是删不掉这篇帖子？”能把第二章那张海报和第七章的权限判断串起来讲，才算把这段代码弄明白了。*

但同时，也不是只要有AI产出就代表我们的懈怠，当你懂某个技术知识时，即便你使用了Vibe Coding，也不知道代码具体时怎么写的，你也可能是“学会的”，只是用AI完成了部分繁琐操作。通常我们再Vibe Coding后也有一个对代码进行Review的行为

### 10.3 使用 AI 辅助学习

在学习时不要过度依赖 AI，不等于我们不能让AI参与到我们的学习环节来。甚至说，让AI辅助你个人学习，效率甚至可能会比你自己学习快许多倍，因为在这个过程中，AI的辅助能为你节省很多步骤，例如查找资料，整理学习文档，为你跟踪学习进度，甚至为你量身订做一套学习计划

甚至于，当我们平常学习一个新领域的知识时，我们甚至不需要自己去读扔个书籍或文档原文，我们甚至可以让AI去读原文，让后让其根据你的个人情况来作为知识中转站教你——大多数人也是这么干的，例如期末某门学科的速成

#### 我们可以从哪里开始

| 遇到的问题 | 先自己做 | 再让 AI 做 | 怎么证明自己学会了 |
|---|---|---|---|
| 不熟悉 Gin 绑定 | 写出请求 JSON 与字段约束 | 解释一个标签，给反例 | 不看答案补一个空白标题测试 |
| 删帖权限不对 | 列出匿名、作者、其他用户的期望结果 | 检查漏掉的用例 | 能指出哪一层取得身份，哪一层做决定 |
| 接口返回 500 | 从请求编号找到错误链，提出猜想 | 给脱敏片段，请它列出验证顺序 | 自己复现、修复并复测 |
| 不熟悉部署语法 | 画出连接关系 | 生成文件初稿 | 能解释每个服务如何启动，能定位错误配置 |

如果你现在只能说“它能跑”，说不出来项目具体的逻辑，就先停一下。关掉对话窗口，试着回答三个问题：为什么这样写？改错哪里会失败？我怎么证明它确实满足需求？

### 10.4 再往前一步：Agentic Engineering

![Gopher 画出图纸，机器人分工施工，最后 Gopher 对照清单验收。](images/agentic-engineering.png)

*把图纸换成接口约定，把验收清单换成那几条删帖请求。即使施工交给了 Agent，谁能删帖、怎样才算做对，依然要由我们说清楚。*

在用户不熟悉项目，或者不会科学使用ai时，单纯的Vibe Coding简直是一场灾难：他会让你的项目杂乱地生长，每遇到一个bug都是“打补丁式”的修复，或者在模型上下文压缩过程中丢失部分关键信息，到时项目朝着胡乱的方向开发，这个时候你就需要去了解一些进阶的Vibe Coding知识，或者说注意事项。在社区中，那些不屑于与Vibe Coder同称呼的人将这种工程称为**Agentic Engineering**，也就是通过科学的范式进行AI辅助开发，包括上下文管理，知识库构建，记忆管理，多Agent编排与A2A等

当任务从一次生成变成多轮修改，可以把业务约束、允许修改的范围、验证命令和人工审查点写下来，让 Agent 按步骤执行，再用 Git 差异与测试结果判断是否接受。以本课为例，“只改部署文件、不得改变删帖规则、提交前跑甲乙两人测试”就是一份很小的任务约定。更深入的 Agent 工作流留待后续课程讲解。

# 总结
这次课程我们系统讲解了如何构建一个单体架构的后端项目，并从v0到v6逐渐开发出了一个标准的CRUD后端项目，甚至使用了docker将我们的项目成功部署

在这之中，最重要的内容应该就是**架构解析**，一个好的系统架构是在无论什么领域内都十分重要的，一个好的架构师，甚至比十个普通开发者更加重要

# 作业
你可以提交任何东西，无论是这次的教程代码，自己做的相关demo，或者你自己做的笔记，都可以用来展示你的学习成果或者困惑。如果你愿意，可以将相关内容提交到`chenhaoran@lanshan.email`，如果你真的提交了的话，我也许会兴致勃勃地请你喝奶茶，尽管我觉得不会有人交（笑）
