# 非关系型数据库概述

在学习过 MySQL 等关系型数据库后，我们可以更好地理解非关系型数据库（NoSQL）的设计思路。关系型数据库的优势在于数据的规范性和严格的表格结构，但这也使得它在某些场景下变得不够灵活，尤其是在面对大规模数据、高并发请求和复杂数据结构时，会面临性能瓶颈。

与此相对，非关系型数据库摒弃了传统的表格结构，通常具有更灵活的数据存储方式，并且能够根据实际需求进行扩展，尤其适合处理大数据量和快速读写的场景。虽然有的非关系型数据库可能不完全遵循 ACID 原则，但通常遵循 CAP 理论，通常有着灵活的数据结构以及更高的性能。

常见的非关系型数据库包括：Redis、MongoDB 、Neo4j等。接下来我们向大家会介绍 Redis , MongoDB和Neo4j。

---
# Redis

## 为什么需要 Redis？

同学们已经学习了 web 开发以及 MySQL，实际上，你们已经有能力去完整地写出一个网站比如电商，个人博客，知乎，微信这些项目的后端部分，只不过可能承载不了过大的访问量，为什么呢？有过一些计算机知识的同学可能会知道我们的 CPU 并不是说会直接操作磁盘，也不会直接去访问内存去获取数据，而是有着好几级缓存的，如果每次 cpu 计算都要去访问磁盘或者内存的话，那么就太慢了。

在 web 开发里面，为了解决这个问题，我们也引入了**缓存**的概念。缓存的作用是将数据存储在访问速度更快的内存中，当请求访问这些数据时，直接从内存中读取，避免频繁访问磁盘和数据库，从而大大提高性能。

Redis 是一种高性能的内存数据存储系统，它是一个 NoSQL 数据库，广泛用于缓存场景。通过 Redis，我们可以将数据库中频繁访问的数据缓存起来，从而减少数据库压力，提高响应速度。

---

## 基础概念

Redis 有着以下的特性，决定了他天生适合当作分布式缓存中间件使用：

- **键值对存储**：Redis 是一个键值对存储数据库，可以将数据以键值对的形式存储在内存中，支持各种类型的数据结构，如字符串、哈希、列表、集合等。
  
- **内存存储**：Redis 将数据存储在内存中，这使得它的读写速度极快，远超传统的磁盘数据库。
  
- **持久化选项**：虽然 Redis 主要作为内存数据库，但它也提供了持久化机制，可以定期将数据保存到磁盘上，以防数据丢失。
  
- **高可用性**：Redis 支持主从复制、分区、哨兵等机制，能够实现高可用的分布式架构。

### Redis 的常见数据结构和命令

先连接 redis
```bash
redis-cli -h localhost -p 6379 -a <password>
```
如果你是 docker 部署，你要先进入要 redis 容器里面：
```bash
docker exec -it redis /bin/bash
```

#### 1. String

字符串，最基本的类型，可以存储任何数据，例如文本或数字。命令如下（不必死记，用到再查即可）：

- `SET [key] [value]`：添加或修改一个已有的 String 类型的键值对。
  
- `GET [key]`：根据 key 获取 String 类型的 value。
  
- `MSET [key1 value1] [key2 value2] ...`：批量添加多个 String 类型的键值对。
  
- `MGET [key1] [key2] ...`：根据多个 key 获取多个 String 类型的 value。
  
- `INCR [key]`：让一个整型的 key 自增 1。（对应的当然有 DECR）
  
- `INCRBY [key] [increment]`：让一个整型的 key 自增并指定步长，例如 `INCRBY num 2` 让 num 值自增 2。
  
- `INCRBYFLOAT [key] [increment]`：让一个浮点类型的数字自增并指定步长。
  
- `SETNX [key] [value]` 或 `SET [key] [value] NX`：添加一个 String 类型的键值对，前提是这个 key 不存在，否则不执行。（分布式锁）
  
- `SETEX [key] [seconds] [value]` 或 `SET [key] EX [value]`：添加一个 String 类型的键值对，并且指定有效期（单位：秒）。

你到这里可能会想，既然是缓存，那么我们应该在这非关系型数据库里面如何存储 MySQL 里面的结构化数据呢？其实很简单，我们 MySQL 里面的一行数据其实对应到 Go 里面就是一个结构体，那么我们可以对这个结构体进行序列化成一个字符串，这样就能当作 json 字符串存储到 string 中了，当然这样也有一个弊端，那就是无法灵活修改 string 的成员，下面的数据类型可以帮我们克服这一点。

---

#### 2. Hash

哈希类型，可以理解为我们 Go 语言里面的 map，虽然你们可能会觉得 redis 本身就是一个 kv 数据库，里面还有一个 kv 类型很奇怪，但是这是必要的，一个 key 的 value 就是所谓的 map，可以理解为key里面又存储了多个key的键值对，相较于上面 json 字符串形式存储数据有着一定的优势，那就是对 json 字符串中的单个数据进行修改很不方便，而 hash 类型则可以对单个字段进行 CRUD。

```
key
├── field1: value1
├── field2: value2
└── field3: value3
```

- `HSET [key] [field1] [value1] [field2] [value2] ...`：添加或修改 hash 类型 key 的 field 的值。注：hmset也行，不过已经弃用了.
  
- `HGET [key] [field]`：获取 hash 类型 key 的 field 的值。
  
- `HMGET [key] [field1] [field2] ...`：批量获取多个 field 的值。
  
- `HGETALL [key]`：获取 key 中的所有 field 和 value。
  
- `HKEYS [key]`：获取 key 中的所有 field。
  
- `HVALS [key]`：获取 key 中的所有 value。
  
- `HINCRBY [key] [field] [increment]`：让指定 field 值增加指定步长。
  
- `HSETNX [key] [field] [value]`：添加 field 的值，前提是 field 不存在，否则不执行。
  

---

#### 3. List

可以看作是一个双向队列，但是查询速度 O(N)，原因在他的底层设计，为了节省内存，所以不支持下标查询，下面是他的命令：

- `LPUSH [key] [element] ...`：向列表左侧插入一个或多个元素。
  
- `LPOP [key]`：移除并返回列表左侧第一个元素，没有则返回 nil。
  
- `RPUSH [key] [element] ...`：向列表右侧插入一个或多个元素。
  
- `RPOP [key]`：移除并返回列表右侧第一个元素。
  
- `LRANGE [key] [start] [end]`：返回指定范围内的所有元素。
  
- `BLPOP [key] [timeout]`：在没有元素时等待指定时间，然后返回列表左侧元素。
  
- `BRPOP [key] [timeout]`：在没有元素时等待指定时间，然后返回列表右侧元素。
  

---

#### 4. Set

相当于C++的 `unordered_set` 或者 Java 的 `HashSet`，可以用于查看共同好友等，底层使用哈希表实现，特点是无序，元素不可重复，查找快，支持交集并集这些功能，没错，理解成你们初中学的集合就行了😁：

- `SADD [key] [member] ...`：向 set 中添加一个或多个元素。
  
- `SREM [key] [member] ...`：移除 set 中的指定元素。
  
- `SCARD [key]`：返回 set 中元素的个数。
  
- `SISMEMBER [key] [member]`：判断元素是否存在于 set 中。
  
- `SMEMBERS [key]`：获取 set 中的所有元素。
  
- `SINTER [key1] [key2] ...`：求 key1 与 key2 的交集。
  
- `SDIFF [key1] [key2] ...`：求 key1 与 key2 的差集。
  
- `SUNION [key1] [key2] ...`：求 key1 和 key2 的并集。
  

---

#### 5. SortedSet

有序集合，其实就是给上面 Set 的 member 换成 Key-Value 的形式，也就是 Key 为元素，Value 为数值，按照 Value 进行排序，可以实现排行榜之类的功能，常见命令如下：

- `ZADD [key] [score] [member]`：添加或更新元素的 score 值。
  
- `ZREM [key] [member]`：删除元素。
  
- `ZSCORE [key] [member]`：获取元素的 score 值。
  
- `ZRANK [key] [member]`：获取元素的升序排名。
  
- `ZCARD [key]`：获取元素数量。
  
- `ZCOUNT [key] [min] [max]`：统计 score 在指定范围内的元素个数。
  
- `ZINCRBY [key] [increment] [member]`：让元素 score 增加指定值。
  
- `ZRANGE [key] [min] [max]`：按升序获取指定排名范围的元素。
  
- `ZREVRANGE [key] [min] [max]`：按降序获取指定排名范围的元素。
  
- `ZRANGEBYSCORE [key] [min] [max]`：按 score 获取指定范围的元素。
  
- `ZDIFF`、`ZINTER`、`ZUNION`：求差集、交集、并集。



#### 其他

其他的数据结构并不算基本的数据结构类型，统一介绍一下：
1. **bitmap**：底层使用 String 类型实现，其实就是一个位图，每一位只需要 1 bit，占用非常小，很适合用于存储文章阅读，签到状况这些数据。
2. **Geo**：底层使用 SortedSet 实现，用于表示经纬度，如果想要找方圆距离多少的数据，就可以用他，本质是将经纬度对应成分数来打分排行的。
3. **Stream**：算是一个新加入的数据结构，用于实现消息队列，但是本身功能并不多，所以大多数人还是会使用专门的消息队列。

#### Redis 中键的设计规范

由于Redis中没有表这一结构，于是我们会需要key按照 `项目名:业务名:类型:主键id` 的方式命名，但并不固定，比如mysql里面的shopping库中的goods表的id为1的数据的 key 可以表示为 `shopping:goods:1`，而这一个 key 对应的 value 可以是结构体（对象）序列化后的 json 字符串,这里值得一提的是，如果你用的 `RDM` 的 redis 图形化界面，这样的命名在图形化界面里面会以**树**的形式出现，显示很清晰，但是 `Datagrip` 这类软件貌似并不支持这个功能。

### go-redis

go 里面既然有 gorm 可以操作 MySQL，那么 go 里面也有一个库可以帮助我们去操作 redis。我们可以通过
```bash
go get github.com/redis/go-redis/v9
```
去获取这个包，然后就可以在 go 里面愉快的操作 redis 了，API使用[教程](https://redis.ac.cn/docs/latest/develop/clients/go/)，下面是一个结构体 -> redis 数据的例子，我们可以使用这个方法来将 MySQL 中的结构化数据缓存到 Redis 中：
```go
package main

import (
	"context"
	"fmt"

	"github.com/mitchellh/mapstructure"
	"github.com/redis/go-redis/v9"
)

type Role struct {
	Role string
	Tag  string
	Age  int
}

func main() {
	cli := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})
	ctx := context.Background()

	cli.HSet(ctx, "白色相簿2", "北原春希", "届不到的爱恋")

	res := cli.HGet(ctx, "白色相簿2", "北原春希")

	fmt.Println(res.Val())

	cli.HDel(ctx, "白色相簿2", "北原春希")

	Role := Role{
		Role: "冬马和纱",
		Tag:  "黑长直钢琴天才 / 明明是我先来的",
		Age:  18,
	}

	cli.HSet(ctx, "白色相簿2:冬马和纱", map[string]interface{}{
		"Role": Role.Role,
		"Tag":  Role.Tag,
		"Age":  Role.Age,
	})

	re := cli.HGetAll(ctx, "白色相簿2:冬马和纱")

	mp, err := re.Result()
	if err != nil {
		fmt.Println(err)
	}
	// 一个将 map 对象反序列化为结构体的工具包
	mapstructure.Decode(mp, &Role)

	fmt.Printf("%+v\n", Role)
}
```
上面的 `白色相簿2` 就是一个 Hash：field 放角色名，value 放名场面——`北原春希` → `为什么这么熟练啊`，`冬马和纱` → `明明是我先来的`。把这些角色换成一条条业务数据，就是最常见的「缓存对象」写法。

Redis 的客户端本身也提供了许多功能，比如 opt 里面的参数可以进行许多优化和扩展，但是这里不过多讲解（因为我也没咋用过），更多 API 还请自己探索。

当然，除了缓存，我们的 Redis 还可以干其他很多事情，比如 bitmap 可以用来做签到/阅读/点赞数据的统计，可以很好的节省空间，geo 可以用来做地图中的“附近的店”的功能，`SET NX` 命令可以用来做分布式锁，redis + lua 脚本可以做一个分布式限流器，但就目前而言，基本不会用到这些，有兴趣可以自己了解。

---

## 旁路缓存（Cache Aside）

### 缓存策略

常见的缓存更新策略。

- Cache Aside（旁路缓存）策略；
- Read/Write Through（读穿 / 写穿）策略；
- Write Back（写回）策略

实际开发中，Redis 和 MySQL 的更新策略用的是 Cache Aside，另外两种策略应用不了。

#### Cache Aside（旁路缓存）策略

Cache Aside（旁路缓存）策略是最常用的，应用程序直接与「数据库、缓存」交互，并负责对缓存的维护，该策略又可以细分为「读策略」和「写策略」。

![](./images/1.png)

**写策略的步骤：**

- 先更新数据库中的数据，再删除缓存中的数据。

**读策略的步骤：**

- 如果读取的数据命中了缓存，则直接返回数据；
- 如果读取的数据没有命中缓存，则从数据库中读取数据，然后将数据写入到缓存，并且返回给用户。

为什么写策略要先更新数据库再删除缓存呢，我们来探讨下面两个场景。

**先删除缓存再更新数据库**

假设某个用户的年龄是 20，请求 A 要更新用户年龄为 21，所以它会删除缓存中的内容。这时，另一个请求 B 要读取这个用户的年龄，它查询缓存发现未命中后，会从数据库中读取到年龄为 20，并且写入到缓存中，然后请求 A 继续更改数据库，将用户的年龄更新为 21。

![](./images/2.png)

最终，该用户年龄在缓存中是 20（旧值），在数据库中是 21（新值），缓存和数据库的数据不一致。

**先更新数据库再删除缓存**

假如某个用户数据在缓存中不存在，请求 A 读取数据时从数据库中查询到年龄为 20，在未写入缓存中时另一个请求 B 更新数据。它更新数据库中的年龄为 21，并且清空缓存。这时请求 A 把从数据库中读到的年龄为 20 的数据写入到缓存中。最终，该用户年龄在缓存中是 20（旧值），在数据库中是 21（新值），缓存和数据库数据还是不一致。

![](./images/3.png)

**但是在实际中，这个问题出现的概率并不高**。
**因为缓存的写入通常要远远快于数据库的写入！**所以在实际中很难出现请求 B 已经更新了数据库并且删除了缓存，请求 A 才更新完缓存的情况。而一旦请求 A 早于请求 B 删除缓存之前更新了缓存，那么接下来的请求就会因为缓存不命中而从数据库中重新读取数据。

当然为了进一步降低缓存不一致的概率，我们可以采用以下方法：

1. 延迟双删：写后先删除一遍，然后过一段时间又删除一遍，当然，实现起来比较复杂，依赖了延迟这段时间，语义上防止比当前写请求还旧的读请求还残留在请求路径上。
2. 版本号机制：实现起来比较简单，使用单调增的版本号来防止读旧数据，每次写 MySQL 都将版本号写回到 Redis，这个版本号由于单调增的机制，不会出现旧数据覆盖新数据的情况，所以可以放心写，这样就不用担心旧数据的情况了。

重建缓存是有一定开销的，可以想象一下，在短时间内访问量比较大的时候，如果此时 Redis 中还没有缓存，那么就会有多个请求尝试去重建缓存，这里就会引起不必要的开销，因为实际上我们只需要有一个请求去重建缓存就可以了，剩下的只需要等待，最简单的方法就是加锁，分布式场景下就用分布式锁，还有个优化策略就是用 singleflight。

Cache Aside 策略适合**读多写少**的场景，不适合写多的场景，因为当写入比较频繁时，缓存中的数据会被频繁地清理，这样会对缓存的命中率有一些影响。的

其他缓存策略自行了解............................

---

## 缓存三剑客：雪崩、击穿、穿透

引入 Redis 后，数据库前面多了一层高速缓存，但也带来了三类典型异常。它们都表现为「请求绕过缓存打到数据库」，只是触发原因不同。

### 缓存雪崩

大量缓存数据在同一时间过期，或者 Redis 整体不可用，导致短时间内大量请求直接访问数据库，数据库压力骤增甚至被拖垮，就是缓存雪崩。

常见处理办法：

- 给缓存过期时间加上随机抖动，避免同一时刻集体失效；
- 用互斥锁或单飞机制，让同一份数据只由一个请求回源重建；
- 热点数据交由后台定时刷新，业务侧不直接触发重建；
- Redis 故障时启用熔断或限流，并通过主从、哨兵、集群提高可用性。

### 缓存击穿

某个访问非常频繁的热点 Key 过期了，大量请求同时发现缓存缺失并涌向数据库，就是缓存击穿。可以把它理解为只发生在单个热点 Key 上的雪崩。

常见处理办法：

- 热点 Key 不设过期时间，由后台异步更新；
- 在即将过期前提前异步续期；
- 用互斥锁保证只有一个请求去数据库重建缓存。

### 缓存穿透

请求的数据既不在缓存中，也不在数据库中。缓存永远无法命中，数据库每次都要白查一遍，恶意请求或误删数据都可能导致这种问题。

常见处理办法：

- 在接口层校验参数，拦截明显非法的请求；
- 数据库查不到时也缓存一个空值或默认值，并设置较短过期时间；
- 使用布隆过滤器提前判断数据是否可能存在，不存在就直接返回。


---

# MongoDB

## MongoDB 的优势

MongoDB 是一个开源的文档数据库，它采用 BSON 格式存储数据，数据存储以文档为单位。与传统的关系型数据库相比，MongoDB 在数据存储方面具有更强的灵活性和扩展性。

MongoDB 不需要事先定义数据模式（schema），也就是说，存储的数据可以是不同结构的，这使得它特别适合存储大量半结构化或非结构化的数据，比如日志文件、社交网络数据等。

---

## 基础概念

- **文档存储**：MongoDB 将数据以文档的形式存储，文档是由键值对组成的对象，通常采用 BSON 格式。这种格式可以非常灵活地存储复杂的数据结构，如嵌套数组和子文档。
  
- **集合**：MongoDB 中的文档是存储在集合（collection）中的，类似于关系型数据库中的表格。不同于传统数据库，MongoDB 的集合不需要事先定义结构，因此在数据存储上更为灵活。
  
- **高可扩展性**：MongoDB 具有内建的分片支持，能够自动将数据分布到不同的服务器上，实现横向扩展。
  
- **强大的查询能力**：MongoDB 提供了丰富的查询语言，支持复杂的查询操作，如聚合查询、文本搜索、地理位置查询等。
  
### Go 操作 MongoDB

mongoDB 我不太熟，我也不咋用，不好直接给你们讲，其实 MySQL + Redis 够用了，本身这节课主要讲的是 Redis ，这里就只讲如何在 go 里面操作 mongoDB 了，例子：
```go
package main

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func main() {
	ctx := context.Background()
	cli, err := mongo.Connect(ctx, options.Client().ApplyURI("mongodb://localhost:27017"))

	if err != nil {
		panic(err)
	}
	collection := cli.Database("test").Collection("users")
	// 增
	result, err := collection.InsertOne(ctx, bson.M{"name": "John Doe", "age": 30})
	if err != nil {
		panic(err)
	}
	// 改
	resp, err := collection.UpdateOne(ctx, bson.M{"_id": result.InsertedID}, bson.M{"$set": bson.M{"age": 31}})
	if err != nil {
		panic(err)
	}
	fmt.Println(resp.ModifiedCount)
	// 查
	var user bson.M
	err = collection.FindOne(ctx, bson.M{"_id": result.InsertedID}).Decode(&user)
	if err != nil {
		panic(err)
	}
	fmt.Println(user)

	// 删
	res, err := collection.DeleteOne(ctx, bson.M{"_id": result.InsertedID})
	if err != nil {
		panic(err)
	}
	fmt.Println(res.DeletedCount)

}
```
默认是使用的 `_id` 当作主键，当然，默认生成的 `_id` 虽然像一个无规则字符串，但是他其实是有规律的，他是是一个 16 进制的数字，默认为主键索引，你可以理解为比较自由的 MySQL 即可，而且他的 collection 里面的不同对象的字段可以不一样。

mongo 相对来说很灵活，不需要你提前建表啥的，同时也有 ACID 的特性，也有事务，bson 的字段也符合我们的 go 里面结构体的 json 直觉的，总之操作起来算是比较方便的，在比如文档，结构多变的数据可以选择 mongo 存储，但是我其实用得都不多。

但是其实本质这些关系型数据库和非关系型数据库你们现在掌握的也是增删查改，对你们来说应该只有 API 和数据结构操作不一样的区别，API 用到的时候再去问 AI 都可以，重要的是怎么用他们，用他们干什么。

---

# Neo4J

Neo4J 是一个图数据库，用「节点」表示实体、用「边」表示实体之间的关系。关系型数据库里查「谁和谁有关系」往往要写多表 JOIN，而图数据库把关系当成一等公民存下来，查关联路径会更自然，适合社交网络、推荐关系、知识图谱、风控关系网这类数据。

之所以会在这里介绍，是因为你们在之后学习agent相关的时候可能会遇到知识图谱等场景，Neo4j在这种场景会有很大的作用，现在只做了解即可

几个基本概念：

- **节点（Node）**：实体，可以带标签和属性，比如 `角色 { name: "北原春希" }`；
- **关系（Relationship）**：连接两个节点，有方向和类型，比如 `(北原春希)-[:同班同学]->(冬马和纱)`；
- **属性（Property）**：节点或关系上的键值数据，比如角色属性、关系发生的时间；
- **Cypher**：Neo4J 的查询语言，用类似画图的模式来描述查询。

还是用刚才的《白色相簿 2》角色关系来举例，建图一段、查图两段：

```cypher
// 建图：三个人，五条关系
CREATE (haruki:角色 {name: "北原春希"}),
       (touma:角色 {name: "冬马和纱"}),
       (setsuna:角色 {name: "小木曾雪菜"}),
       (haruki)-[:同班同学]->(touma),
       (haruki)-[:暗恋]->(touma),
       (haruki)-[:恋人]->(setsuna),
       (touma)-[:情敌]->(setsuna),
       (touma)-[:好朋友]->(setsuna);
```

```cypher
// 查图 ：从春希出发，按方向列出他的三条关系
MATCH (h:角色 {name: "北原春希"})-[r]->(other)
RETURN type(r) AS 关系, other.name AS 对象;
```

这类「从一个人出发，顺着关系往外找」的查询，正是图数据库的强项。如果换成关系型数据库，通常需要人物表、关系表、中间关联表再配合多次 JOIN；数据层级越深，SQL 越啰嗦。Neo4J 也有索引、事务和约束，但本节只作入门了解，真要用的时候再去看部署、Cypher 语法和 Go 驱动即可。

## 作业

1. 尝试在本机上面部署 Redis（docker，虚拟机，物理机都可以），尝试用 go-redis 敲一下各种数据结构的增删查改（无需提交）
2. 在上节课你们使用关系型数据库实现了一个通讯录，接下来你们可以加一个 Redis 缓存，注意你的缓存策略，
3.    (选做)考虑一下缓存击穿，缓存雪崩，缓存穿透这几个常见问题和解决办法。
4. （选做）了解如何用 redis 实现分布式锁和分布式限流。
