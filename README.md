# Feed System · 短视频信息流

基于 Go 和 Vue 3 的短视频 Feed 系统。用户可以注册登录、发布视频、点赞、评论和关注作者，并浏览最新流、关注流、点赞榜与热门榜。热门榜是按互动热度排序，不是个性化推荐。

## 快速上手

需要 Git 和 Docker Compose。Windows 可以使用 Docker Desktop。

```bash
git clone https://github.com/jcj46548-ux/feed-system.git
cd feed-system
docker compose up -d --build
docker compose ps
```

- 前端：[localhost:5173](http://localhost:5173)
- 后端 API：[localhost:8080](http://localhost:8080)
- RabbitMQ 管理台：[localhost:15672](http://localhost:15672)

打开前端，注册并登录，准备一个可播放的视频 URL 和一个封面 URL。发布后刷新最新流，确认视频出现，再尝试点赞和评论。时间线由 Worker 异步更新，不保证发布后立即出现在缓存中。

Compose 默认配置仅用于本地演示，不要直接部署到公网。出现启动问题时，先用 `docker compose logs backend worker` 查看日志。停止环境用 `docker compose down`。

## 一条视频如何进入 Feed

1. **发布落库**：API 在同一个 MySQL 事务里写入视频和 Outbox 事件，避免只写成其中一条。
2. **异步更新时间线**：Worker 轮询 Outbox，通过 RabbitMQ 投递事件；消费端以发布时间为分数，把视频 ID 写进 Redis ZSET。
3. **读取与回源**：最新流从时间线取 ID，按本地缓存 → Redis → MySQL 获取详情。详情未命中时批量查库，输出顺序仍以时间线为准；时间线不可用时从 MySQL 读取。
4. **组装响应**：已登录用户的点赞状态按当前页的视频 ID 批量查询，不对每张卡片单独查库。

MySQL 保存业务数据，Redis 主要加速读取，RabbitMQ 解耦发布和异步更新。Outbox 保证业务数据与待投递事件一起落库，但不等于消息恰好投递一次。

## 从代码看实现

| 想看什么 | 入口 |
| --- | --- |
| Feed 路由、参数和鉴权 | [router.go](backend/internal/http/router.go)、[handler.go](backend/internal/feed/handler.go) |
| 最新流与冷热回退 | [latest.go](backend/internal/feed/latest.go)、[repo.go](backend/internal/feed/repo.go) |
| 视频详情批量读取 | [video_cache.go](backend/internal/feed/video_cache.go) |
| 关注流、点赞榜与热门榜 | [lists.go](backend/internal/feed/lists.go)、[popularity.go](backend/internal/feed/popularity.go) |
| 发布事务与异步投递 | [video_service.go](backend/internal/video/video_service.go)、[outboxworker.go](backend/internal/worker/outboxworker.go) |
| Vue Feed 页面与接口请求 | [FeedView.vue](frontend/src/views/FeedView.vue)、[feed.ts](frontend/src/api/feed.ts) |

最新流目前使用时间游标，同一毫秒多条视频跨页时可能漏项；热榜是 Redis 短期快照，不承诺长期稳定翻页。项目使用 Go、Gin、GORM、MySQL、Redis、RabbitMQ，以及 Vue 3、Vite 和 TypeScript。

## 测试与开发

```bash
cd backend
go test ./...
go vet ./...
```

接口可用 [Postman 集合](test/postman.json) 调试。容器内使用 [Docker 配置](backend/configs/config.docker.yaml)；在本机运行 Go 进程并连接 Compose 依赖时，可用 [本地 Compose 配置](backend/configs/config.compose-local.yaml)。表结构与原始设计说明见 [短视频 Feed 系统设计](短视频Feed系统设计.md)。
