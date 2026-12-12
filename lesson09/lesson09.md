# 第 10 节课　单体架构开发实战

![Mini Forum 的三层小楼，依次接收请求、核对业务规则、存取数据](images/mini-forum.png)

## 第一章　从前几节课的作业说起

### 1.1 这节课要做什么？

还记得 Web 开发那节课最后留的作业吗？当时我们要写一个论坛的服务端，支持注册、登录、发帖、看帖、删帖等功能。后来学 MySQL 和 Redis 时，大家又尝试给通讯录加上数据库和缓存。

这几次作业有一个共同的难点。单独让你写一条 SQL，查出最新的十篇帖子，你大概知道怎么写。让你用 Gin 返回一段 JSON，你可能也觉得挺简单。但如果负责前端的同学来问你，“论坛首页我已经写好了，现在要把真实的帖子展示出来，你的接口怎么调？”这时候，你得把前面学过的东西连起来了。

比如，你们至少要商量清楚这么几件事。

- 前端应该往哪个地址发请求？想看第二页时，怎么告诉后端？
- 首页只展示标题和作者，点进去才看正文。这两次请求要拿的数据有什么区别？
- 如果论坛刚上线，一篇帖子都没有，前端怎么区分“暂时没有帖子”和“服务器出错了”？

这节课我们就把之前的论坛作业接着做下去，给它起个名字叫 **Mini Forum**。我们会从一个能接收 HTTP 请求的 Go 程序开始，逐步把它做成一个可以注册、登录、发布和浏览帖子的论坛后端，最后用 Docker 把它跑起来。

### 1.2 我们要做一个什么样的后端？

先把论坛的功能分成两块。

| 模块 | 用户可以做什么 | 后端需要处理什么 |
| --- | --- | --- |
| 用户与登录 | 注册账号、登录、保持登录状态、退出登录 | 保存账号信息，核对登录凭证，识别当前用户，管理登录状态 |
| 帖子 | 发帖、翻看列表、阅读详情、删除自己的帖子 | 检查内容，保存和查询帖子，判断当前用户有没有删除权限 |

我们把这两块功能写在同一个 Go 项目里，一起编译成一个可执行程序，作为一个整体部署。这就是本节课采用的**单体架构**。对这个小论坛来说，一个这样的应用就可以承担接收请求、处理业务、读写数据和返回结果的工作。

拿发帖举个例子。用户填好标题和正文，点击“发布”。前端把内容发给后端，后端先确认用户是谁，再检查标题和正文是否符合要求。保存成功后，后端把新帖子的编号返回给前端，前端就能带着这个编号打开刚刚发布的帖子。

这个过程中，前端不需要知道后端用了哪条 SQL，也不用关心帖子表的字段是怎么设计的。只要双方约定好请求怎么发、结果怎么读，后端就可以逐步改进内部实现。接下来，我们先把这份约定写出来。

### 1.3 先让服务器回一句 pong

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

> [!NOTE]
> `/ping` 只用于检查 HTTP 服务能否应答，不计入八个业务接口。它没有查询数据库，所以收到 pong 也不能证明注册一定成功。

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

</details>

## 第二章　RESTful API 设计

### 2.1 平时说的 CRUD 项目，到底在做什么？

大家在学数据库时已经写过增删改查。把这四个操作对应的英文单词首字母拿出来，就是 **CRUD**。以论坛里的一篇帖子为例：

| 操作 | 用户在页面上的动作 | 后端对数据做了什么 | 常见 SQL 操作 |
| --- | --- | --- | --- |
| Create（增） | 写完帖子，点击发布 | 新增一条帖子记录 | INSERT |
| Read（查） | 刷新首页，或点进某篇帖子 | 查询多条记录或指定的一条记录 | SELECT |
| Update（改） | 发现标题有错别字，改完保存 | 更新已有记录的部分字段 | UPDATE |
| Delete（删） | 删除自己发布的帖子 | 删除对应的记录 | DELETE |

我们常说一个项目“主要就是 CRUD”，通常是说它的核心业务围绕几类数据的增删改查展开。到了 Web 开发里，这四个字母还没说明用户怎么操作这些数据。

比如，数据库里删掉一条记录可能只需要一条 SQL。做成论坛的删除功能，你还得回答三个问题：要删除哪一篇？发请求的人是谁？这篇帖子是他发的吗？

所以这节课我们会把发帖、查列表、看详情和删帖完整走一遍。编辑帖子用来讲更新接口的设计，课堂不再重复实现。省下来的时间，我们用来解决上面那个“谁能删”的问题。

### 2.2 API 是前后端之间的约定

假设现在前后端分工合作，你负责后端，另一位同学负责论坛首页。你告诉他：“查帖子列表的函数我已经写好了，叫 GetPosts。”

他能在浏览器里直接调用你 Go 程序里的 GetPosts 吗？在我们这个通过 HTTP 通信的项目里，他需要的是下面这些信息。

| 前端关心的问题 | 我们给出的约定 |
| --- | --- |
| 去哪里拿帖子？ | 向 `/api/v1/posts` 发送 GET 请求 |
| 怎么获取第一页的十篇？ | 带上查询参数 `page=1&page_size=10` |
| 返回的帖子按什么顺序排列？ | 新发布的排在前面 |
| 成功时会拿到什么？ | HTTP 200，在响应的 `data` 字段里拿到帖子数组 |
| 没有帖子怎么办？ | HTTP 200，`data` 是空数组 `[]` |
| 页码写成了负数怎么办？ | HTTP 400，响应体给出错误信息 |

把请求方法、地址、参数、返回数据和可能出现的错误约定好，我们就设计出了一个 Web API。现在，前端可以先拿示例数据写页面，后端也可以开始实现查询逻辑。

### 2.3 REST 对接口设计有什么要求？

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

### 2.4 为什么发帖和查帖子可以用同一个地址？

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

现在让同一个地址配上不同的 HTTP 方法，看看含义怎么变。

| HTTP 方法 | 路径 | 这次请求的意思 |
| --- | --- | --- |
| GET | `/posts` | 获取帖子列表 |
| POST | `/posts` | 往集合里新增一篇帖子，由服务端分配 ID |
| GET | `/posts/7` | 读取 7 号帖子 |
| PUT | `/posts/7` | 用提交的完整内容替换 7 号帖子的可编辑内容 |
| PATCH | `/posts/7` | 对 7 号帖子做局部修改，例如只改标题 |
| DELETE | `/posts/7` | 删除 7 号帖子 |

**为什么发帖用 POST /posts，而不是 POST /posts/7？** 在这个项目里，发布之前前端还不知道新帖子的 ID。它只知道自己想给帖子集合增加一条记录。等后端创建成功，才会把分配到的 ID 返回来。

**PUT 和 PATCH 怎么选？** 假设一篇帖子的可编辑字段只有标题和正文。用 PUT 做完整替换时，客户端按约定把这两项都提交上来。用 PATCH 改标题时，可以只交新标题，原正文保留。具体允许改哪些字段、漏传时怎么处理，都要在接口文档里写清楚。

再回忆一下 Web 课讲过的幂等性。连续提交两次相同的发帖请求，可能生成两篇帖子。连续删除两次 7 号帖子，第一次成功，第二次可能提示找不到，但最后 7 号帖子都处于已删除的状态。判断幂等性时，看重复请求对资源产生的预期效果，不能只比较两次响应的状态码。

### 2.5 请求参数到底放哪里？

前端用 JavaScript 写页面，后端用 Go 定义帖子结构体。前端不认识 Go 的 Post 类型，双方怎么传一篇帖子？我们可以约定用 JSON（JavaScript Object Notation）描述数据。对象用花括号，数组用方括号，值可以是字符串、数字、布尔值、null，也可以继续嵌套对象和数组。比如列表可以是一组帖子对象。

JSON 是文本，人眼可以直接读，多数编程语言也都有现成的解析工具。Go 把结构体变成 JSON 的过程叫序列化（Marshal），把收到的 JSON 填进结构体叫反序列化（Unmarshal）。Gin 的 c.JSON 和 ShouldBindJSON 分别帮我们做了这两件事。

我们的接口统一加上 `/api/v1` 前缀。这里的 v1 是前后端约定的接口版本。以后即使后端给帖子详情加上 Redis 缓存，只要接口约定没变，前端依然请求原来的地址。

先看两个查询请求。

```http
GET /api/v1/posts/7 HTTP/1.1
Host: localhost:8080
```

```http
GET /api/v1/posts?page=2&page_size=10 HTTP/1.1
Host: localhost:8080
```

第一条要的是特定的一篇帖子，所以把 7 写在路径中。第二条要的是一批帖子，问号后面的参数决定从结果里选哪一页。假设现在有 23 篇帖子，每页 10 篇，第 2 页返回排序后的第 11 到第 20 篇，第 3 页只有 3 篇。这里的第 11 篇指排序后的位置，跟 ID 是否等于 11 没有必然关系。

再看一条最终版的发帖请求。尖括号里的内容需要换成登录后取得的凭证。

```http
POST /api/v1/posts HTTP/1.1
Host: localhost:8080
Content-Type: application/json
Authorization: Bearer <access_token>

{
  "title": "周六有人一起自习吗？",
  "content": "上午九点，图书馆一楼见。"
}
```

请求头和正文之间有一个空行。Content-Type 告诉后端正文按 JSON 解析，Authorization 携带身份凭证。标题和正文是这次要提交的数据，所以放进请求体。

| 位置 | 适合放什么 | 在 Gin 里怎么取 |
| --- | --- | --- |
| 路径参数 Path | 具体是哪一篇帖子 | `c.Param("id")` |
| 查询参数 Query | 页码、每页数量等查询条件 | `c.DefaultQuery("page", "1")` |
| 请求头 Header | 凭证、正文格式等请求信息 | `c.GetHeader("Authorization")` |
| 请求体 Body | 标题、正文等要提交的数据 | `c.ShouldBindJSON(&req)` |

**为什么不顺便把作者 ID 也放进请求体里？** 因为任何人都可以修改自己发出的 JSON。假如后端直接相信 `"author_id": 7`，别人就可以冒充 7 号用户发帖。后端应该从验证过的身份凭证里确定作者。

### 2.6 HTTP 状态码与统一响应体

我刚开始写项目时，每写一个接口，就单独定义一个响应结构体。登录要返回令牌，发帖要返回帖子，单独定义看起来很自然。写着写着我发现，几乎每个结构体里都有一份 `Code` 和 `Message`。要是想再加个方便查日志的请求编号，难道每个结构体都要改一遍？

大家还记得第二节课学过的泛型吗？这里刚好能用上。把每次都要写的字段提出来，留一个位置给各个接口自己的数据。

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

继续看刚才的发帖请求。假设当前用户的 ID 是 3，后端给新帖子分配的 ID 是 7，成功时可以这样响应。

```http
HTTP/1.1 201 Created
Content-Type: application/json

{
  "code": 0,
  "message": "发布成功",
  "data": {
    "id": 7,
    "author_id": 3,
    "title": "周六有人一起自习吗？",
    "content": "上午九点，图书馆一楼见。"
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

| 发生了什么 | HTTP 状态码 | 前端拿到结果后可以做什么 |
| --- | --- | --- |
| ID 写成了 abc | 400 Bad Request | 检查拼接请求地址的代码 |
| 没带有效的登录凭证 | 401 Unauthorized | 尝试刷新凭证，必要时提示重新登录 |
| 已经登录，但这篇帖子属于别人 | 403 Forbidden | 提示没有删除权限 |
| ID 合法，但帖子已经不存在 | 404 Not Found | 刷新列表，移除过期的展示内容 |
| 作者删除成功 | 204 No Content | 从列表移除帖子，无须再解析 JSON 正文 |
| 查询时数据库发生异常 | 500 Internal Server Error | 提示稍后重试，保留请求编号方便排查 |

这里特别容易混淆的是 401 和 403。拿论坛来说，401 表示后端还不能确认你是谁；403 表示已经认出你了，但你无权删除别人的帖子。换个账号重新登录可能改变权限，单纯给原账号刷新凭证不会让它变成作者。

### 2.7 Mini Forum 的八个接口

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

## 第三章　三层架构与项目目录设计

### 3.1 为什么要分层？

前面讲 Gin 时，我们可以直接在路由后面写一个匿名函数，收到请求就返回 pong。照这个写法，注册接口也可以在一个函数里完成。先把这个函数要做的事情按顺序写成伪代码。

```text
收到 POST /api/v1/auth/signup
    读取 JSON，检查用户名和密码的格式
    查询用户表，看这个名字有没有人用
    如果已经有人用了，返回 409
    计算密码哈希，保存用户记录
    创建成功，返回 201 和新用户的编号
```

写到这里，我们顺手再接个需求。论坛要在注册页面加一个提示，用户刚填完名字就能看到“这个名字已经被占用了”，不用填完密码、点了注册才知道。

查询用户名的逻辑刚刚写过，可直接调用注册函数显然不合适，它还会创建账号。最容易想到的办法，就是把查重的几行代码复制过去。

再过几天，论坛规定几个特殊的用户名要留给管理员。数据库里虽然没人叫这个名字，普通用户也不能注册。要是两个地方只改了一个，页面上就会显示“可以注册”，点提交却失败了。

这就是我们拿来讲分层的例子。**查数据库里有没有这个名字**和**判断这个名字能不能注册**，一开始看起来像同一件事，需求稍微变一下，区别就出来了。

> 这里用注册页的提示说明代码复用，实际项目仍然只做上一章约定的八个接口。

往届课件讲架构设计时提到了三个词。放在刚才这个例子里就很好理解了。

- **封装**。把查用户名的过程写成 `UserExists`，调用它的人只需要给出用户名，关心查询结果和错误。
- **分层**。把接收 HTTP 请求、判断能否注册、执行数据库查询这三件事分开。
- **解耦**。以后如果改用另一种查询方式，只要 `UserExists` 的约定不变，负责注册的代码就可以照常调用它。

经常听到的“高内聚、低耦合”，放到这里，就是把有关注册资格的规则放在一起，同时让它尽量少依赖 HTTP 和 SQL 的具体写法。

### 3.2 三层架构

回头看开篇图里的橙色纸条。楼上的 Gopher 负责接收请求，中间那位核对业务规则，楼下那位查找和保存记录。换成注册接口，纸条上写的是用户名和密码。走到最下面时，交给数据库保存的密码已经变成了哈希值。三层在同一个程序里，通过 Go 函数互相调用。

传统的三层架构把应用分成表示层、业务逻辑层和数据访问层。往届课件常把对外处理请求的这一层叫作 API 层。沿用今年 Web 课的命名，我们把处理 HTTP 请求的函数放进 handler 包。

| 传统分层 | 论坛里的代码 | 注册时具体做什么 |
| --- | --- | --- |
| 表示层（Presentation Layer） | Handler | 从 JSON 取出用户名和密码，检查输入格式，把结果写成 HTTP 响应 |
| 业务逻辑层（Business Logic Layer） | Service | 判断用户名能否注册，调用密码哈希工具，组织创建用户的步骤 |
| 数据访问层（Data Access Layer） | DAO | 通过 GORM 查询用户、写入用户表，返回结果和错误 |

这里的 DAO 是 Data Access Object 的缩写。同学们后面看到的 `dao/mysql` 和 `dao/cache` 都属于数据访问层。注册阶段只需要 MySQL，等用到 Redis 时我们再加 cache 包。

三层都在同一个 Go 程序里运行，层与层之间直接调用函数。即使把三个函数暂时写在同一个文件里，也能按职责分层。等职责分清了，再来看代码放在哪个目录就容易多了。

### 3.3 一次注册请求怎样走完三层？

假设有人注册时填了用户名 `Claran`。下面三段代码摘自注册流程的不同位置，先看谁调用谁、各自返回什么。

#### Handler 接收请求

```go
var req dto.SignUpRequest
if err := c.ShouldBindJSON(&req); err != nil {
    // 请求格式有误，直接返回 400，不再查数据库。
    response.Fail(c, http.StatusBadRequest, 10003, "请检查用户名和密码")
    return
}

// 传给 Service 的是注册需要的数据，不需要把整个 Gin 上下文交给它。
result, err := service.SignUp(req)
```

Handler 拿到结果后再决定 HTTP 响应。比如创建成功返回 201，用户名冲突返回 409。这里先看最容易混淆的一点：用户名没填，Handler 读完请求就能发现。用户名已经被别人注册了，光看这次请求可看不出来。

#### Service 决定能不能注册

```go
// SignUp 内部，先判断查询本身有没有成功。
exists, err := mysql.UserExists(req.Username)
if err != nil {
    return dto.SignUpResponse{}, err
}
if exists {
    return dto.SignUpResponse{}, ErrUsernameTaken
}
```

这两段 if 能不能合成一个？假如数据库连接失败，后端根本不知道名字有没有人用。这时提示“用户名已被占用”，用户换十个名字都解决不了问题。只有查询成功且结果为 true，Service 才能判断名字已被占用。

接下来，Service 调用封装好的 bcrypt 函数处理密码，构造用户记录，再交给 DAO 写入。我们说的“组织业务流程”，具体就是决定这些操作的顺序，以及哪一步失败后该停下来。

#### DAO 负责跟数据库打交道

```go
// UserExists 只回答用户表中有没有这条记录。
func UserExists(username string) (bool, error) {
    var count int64
    err := DB.Model(&model.User{}).
        Where("username = ?", username).
        Count(&count).Error
    return count > 0, err
}
```

如果以后要限制某些名字注册，改的是 Service 里的注册规则。DAO 仍然如实回答数据库里有没有这个名字。否则，登录时复用同一个查询函数，就可能把一个根本不存在的账号当成已注册用户。

还有一个细节。两个人同时注册同一个名字，都有可能在对方写入前查到“还没人用”。所以用户表还需要唯一索引，写入时遇到用户名冲突也要按注册冲突处理。

往届课件把这种分工概括为**“两边薄，中间厚”**。这里说的厚薄看的是业务规则集中在哪里。简单的查询接口，Service 可能只有一两行，没必要为了凑够三层的代码量多写几次判断。

### 3.4 为什么注册一个用户，要写三个结构体？

回到注册接口。前端提交用户名和密码，数据库要存用户名和密码哈希，注册成功后前端又只需要用户 ID 和用户名。同一个用户，在这三个地方需要的字段并不一样。

先看接口两端。在 `dto/user.go` 里，我们用两个 DTO（Data Transfer Object，数据传输对象）分别约定前端能提交什么、后端会返回什么。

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

第五节课讲中间件时，把执行顺序画成了 A → B → C → B → A。现在我们把中间的业务处理函数展开，看看注册时会发生什么。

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

### 3.6 V0 的目录结构与包依赖

第一版只完成用户注册，先用包级函数把请求走通。对照前面的调用过程，看看每段代码放在哪里。

```text
mini-forum/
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

> 本章关于解耦、分层、封装和 Service、DAO 职责划分的讲解参考了蓝山 Go 组的 [2024 年单体架构实战](https://github.com/LanshanTeam/Courseware-Backend-Go-2024/blob/main/lesson11/单体架构实战.md)和 [2025 年单体架构实战](https://github.com/LanshanTeam/Courseware-Backend-Go-2025/blob/main/lesson10/10.md)。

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

接下来准备一个名为 forum 的空数据库。第六节课已经讲过怎么启动 MySQL，这里直接使用现成的库。没有现成环境时可以用 [V0 启动说明](code/v0/README.md) 里的临时容器。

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

### 4.3 先把 DAO 写到能查、能存

从注册需求倒推，当前只需要两个操作。[dao/mysql/user.go](code/v0/dao/mysql/user.go) 中的 `UserExists` 查用户名，`CreateUser` 写入记录。前者返回两个值，一个回答“查到了吗”，另一个回答“查询成功了吗”。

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

### 4.4 在 Service 里把注册步骤串起来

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

### 4.5 约定响应，再写 Handler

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

## 第五章　把依赖交给调用方（V1）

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

## 第六章　用 Viper 管配置，用 Zap 查问题（V2）

同样是注册失败，用户名重复时，换个名字就可以了。数据库连不上时，换十次名字也没用。前端拿到一句“注册失败”，我们怎么知道这次到底卡在哪一步？

### 6.1 先让日志回答两个问题

第一，**哪一次请求失败了？** 第二，**程序执行到哪一步出了错？** 用 `fmt.Println(err)` 能看到一句错误。可是十个人同时注册时，终端里好几条输出挤在一起，光看一句错误很难知道它对应谁的请求。

Zap 是 Go 的一个结构化日志库。所谓结构化，就是把事件名和需要查询的信息分开存。下面摘自 [V2 的注册 Handler](code/v2/handler/user.go)。

```go
zap.L().Error("signup.failed",
    zap.String("request_id", c.GetString("request_id")),
    zap.Error(err),
)
```

`zap.L()` 取出项目初始化好的 Logger，`Error` 表示这次操作失败了。第一项是稳定的事件名，后面两个字段分别保存请求编号和错误文本。这样我们既可以按事件名找出所有注册失败，也可以按编号只看一位同学刚才那一次请求。

### 6.2 把 Logger 接到项目里

打开 [main.go](code/v2/main.go)，按启动顺序看。先调用 `config.Load()`，再用读出的日志级别初始化 Logger，最后连接数据库、注册路由。配置都没读成功时，Zap 还没准备好，所以入口用标准库 `log` 报告启动错误。

[初始化函数](code/v2/util/logger/logger.go)中，先看这几行就够了。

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

| 级别 | 论坛里什么时候用 | 示例 |
| --- | --- | --- |
| Debug | 排查时才需要的细节 | `http.start`，请求刚进来 |
| Info | 正常运行中值得保留的事件 | `forum.start`、`http.request` |
| Warn | 某项能力出了问题，还有其他处理办法 | 后面读缓存失败，仍可以查 MySQL |
| Error | 本次操作因内部故障失败 | `signup.failed`，查重时连不上数据库 |

日志级别设成 `info` 时，表中第一行不会输出。用户名重复是已知的业务结果，访问日志里的 409 已经说明了情况。一次注册失败也不该调用 `Fatal`，否则其他人正在使用的服务会一起退出。

### 6.3 顺着请求编号找到原因

再看[日志中间件](code/v2/middleware/log.go)。在 `c.Next()` 前生成编号，既存到当前请求的上下文，也写进 `X-Request-ID` 响应头。等 Handler 写完响应，中间件就能拿到最终状态码。下面把一次数据库连接失败的输出简化一下，看看前后端各自能读到什么。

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

### 6.4 不重启服务，临时打开 Debug

按 [V2 启动说明](code/v2/README.md)运行程序，保持服务端终端可见。演示前确认没有设置 `LOG_LEVEL`，因为环境变量的优先级高于文件。

1. 先用 `curl.exe -i http://127.0.0.1:8080/ping` 发一次请求。默认 `info` 级别下能看到 `http.request`。
2. 把 [config.yaml](code/v2/config.yaml) 的 `level: info` 改成 `level: debug` 并保存。再发一次，相同编号下会多出一条 `http.start`。
3. 把级别改回 `info`。再访问一次，确认只保留完成记录。

这个变化靠两处代码配合。[Viper](code/v2/config/config.go) 的 `WatchConfig()` 监听文件，回调解析新级别，成功后调用 `cfg.Level.SetLevel(level)`。Logger 和配置共享一个 `zap.AtomicLevel`，所以已经创建的 Logger 也能读到新值。级别写错时沿用上一次有效值。

**这里仅热更新日志级别。** 修改监听地址并不会让已经打开的端口跟着变化，数据库连接同样需要重启后重新建立。

<details>
<summary>拓展阅读 · 想把日志同时写到文件和终端怎么办？</summary>

先想清楚每份日志给谁看、要保留哪些级别，再决定如何组织输出。我的笔记 [Zap 与 Viper](https://www.claran-blog.work/posts/go-viper-zap/) 里有输出格式、日志双写和文件管理的例子。本项目统一写到标准输出，后面放进容器也能直接查看。

</details>

## 第七章　从登录到发帖（V3、V4）

### 7.1 登录时，服务端拿什么和密码比较？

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

这就是第五节课讲的洋葱模型。验证失败时不会进入发帖函数，外层日志中间件依然可以记录这次 401。验证通过后，Handler 从当前请求取出用户 ID，把它与标题、正文一起交给 Service。即使有人在 JSON 中另填一个 author_id，也不能替换这个身份。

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

## 第八章　让帖子详情用上 Redis（V5）

### 8.1 只给详情加缓存

假设首页有一篇很热门的招新帖，一百个人点进去，查的都是同一个 ID。给它设计一个键 `post:v1:7`，缓存这篇帖子 5 分钟。

列表先保留数据库查询。它有不同页码和页大小，新发一篇帖子还可能改变很多页的内容。先缓存详情，我们只需要关心一个 ID 对应的一个键。

![第一次读回源，第二次读命中，删除后再读为 404](images/cache.svg)

### 8.2 把第七节课的旁路缓存写进 Service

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

## 第九章　把论坛放到另一台机器上运行（V6）

### 9.1 先处理两个容易写错的地址

现在论坛在自己的电脑上可以运行，换一台机器时，最容易出问题的是配置。回看第八节课的 Compose，今天在 Web 和数据库之外再加一个 Redis。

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

## 第十章　Vibe Coding：把部署文件交给 AI 之后

写到这里，你已经能解释每个服务的职责。现在我们试着把重复的配置工作交出去。课堂把“用自然语言描述意图，让模型实现，自己根据运行结果持续调整”的方式称为 Vibe Coding。最容易被忽略的一步，是判断一次成功运行究竟证明了什么。

### 10.1 把部署需求告诉 AI

有了前面确定的服务名、端口和持久化要求，我们就可以把部署文件交给 AI 起草。下面是这次演示使用的提示词。

> 阅读 go.mod、程序入口与配置样例。只生成 Dockerfile 和 compose.yaml。Go 应用、MySQL、Redis 一起启动，应用从环境变量读取连接配置。为 MySQL 配置数据卷，检查依赖就绪状态。仅向本机发布应用端口。不要修改业务代码，不要复制密钥及本地日志。如现有代码不满足部署条件，先列出来。给出验证方法。

它能很快把明确的需求变成一份可检查的初稿，还能解释陌生选项。代价是它可能合理地猜错配置键、端口和启动条件。连续让它“修到能跑”时，改动范围还可能越来越大，最后没人知道是哪次修改生了效。

### 10.2 怎样检查生成的部署文件

1. **看改动。** 在 VSCode 查看源代码管理，逐个打开新增文件。是否改了登录逻辑？构建时有没有把 .env 打进镜像？别把真实密码、Token 或私人日志贴进对话。
2. **核对假设。** 把生成的环境变量与 Viper 绑定逐项对照。看到 localhost 就问它指向哪个容器。检查端口映射和应用监听地址。
3. **亲自验证。** 先跑 `docker compose config --quiet` 检查配置，再跑 `docker compose up -d --build` 和 `docker compose ps`。配置能解析、进程能启动、业务能完成，是三件不同的事。
4. **找反例。** 甲登录并发帖，乙不能删除。重启应用再查，帖子还在吗？结合请求日志查缓存。确认结果后再提交，保留一个能解释的改动。

### 10.3 初学者可以从哪里开始

| 遇到的问题 | 先自己做 | 再让 AI 做 | 怎么证明自己学会了 |
|---|---|---|---|
| 不熟悉 Gin 绑定 | 写出请求 JSON 与字段约束 | 解释一个标签，给反例 | 不看答案补一个空白标题测试 |
| 删帖权限不对 | 列出匿名、作者、其他用户的期望结果 | 检查漏掉的用例 | 能指出哪一层取得身份，哪一层做决定 |
| 接口返回 500 | 从请求编号找到错误链，提出猜想 | 给脱敏片段，请它列出验证顺序 | 自己复现、修复并复测 |
| 不熟悉部署语法 | 画出连接关系 | 生成文件初稿 | 能解释每个服务如何启动，能定位错误配置 |

如果你现在只能说“它能跑”，就先停一下。关掉对话窗口，试着回答三个问题：为什么这样写？改错哪里会失败？我怎么证明它确实满足需求？

### 10.4 再往前一步：Agentic Engineering

当任务从一次生成变成多轮修改，可以把业务约束、允许修改的范围、验证命令和人工审查点写下来，让 Agent 按步骤执行，再用 Git 差异与测试结果判断是否接受。以本课为例，“只改部署文件、不得改变删帖规则、提交前跑甲乙两人测试”就是一份很小的任务约定。更深入的 Agent 工作流留待后续课程。

回到论坛的删除功能。前端传来的帖子 ID 只能说明想删哪一篇。通过凭证确认是谁，通过数据库确认帖子属于谁，再由业务规则决定能否删除。每一步都可以用请求、代码或日志证明。
