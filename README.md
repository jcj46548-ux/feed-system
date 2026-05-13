# feedsystem_video_go

基于 Go + Vue 的短视频 Feed 系统，覆盖账号、视频、点赞、评论、关注、推荐流、热门榜等核心场景。后端拆分为 API 服务与异步 Worker 服务，使用 Redis 优化高频读和热榜计算，使用 RabbitMQ 解耦互动事件与热度更新，支持 Docker Compose 一键启动完整环境。

## 项目亮点

- **Feed 流分页设计**：支持最新流、点赞数排序流、热门榜和关注流；热门榜采用快照分页，减少实时热度变化导致的重复、漏页问题。
- **Redis 缓存优化**：实现 Token 缓存、视频详情缓存、匿名 Feed 缓存、热榜 ZSET，并支持缓存失效、回源回填和异常降级。
- **RabbitMQ 异步处理**：点赞、评论、关注、热度更新等事件通过 MQ 投递，由独立 Worker 消费处理，降低接口响应压力。
- **多级降级策略**：Redis 或 MQ 不可用时，核心业务可回退 MySQL 或同步直写，保证数据可落地、功能可用。
- **前后端完整闭环**：前端使用 Vue3 + Vite + Pinia + Vue Router，提供 Feed 浏览、视频详情、用户主页、登录注册等页面。
- **容器化部署**：通过 Docker Compose 编排 MySQL、Redis、RabbitMQ、后端 API、Worker 和前端服务。

## 技术栈

| 模块 | 技术 |
| --- | --- |
| 后端 | Go, Gin, GORM, JWT |
| 数据库 | MySQL |
| 缓存 / 热榜 | Redis, ZSET |
| 消息队列 | RabbitMQ |
| 前端 | Vue3, Vite, TypeScript, Pinia, Vue Router |
| 部署 | Docker, Docker Compose, Nginx |
| 测试与调试 | Go test, Postman Collection |

## 目录结构

```text
.
├── backend/                 # Go 后端 API 与 Worker
│   ├── cmd/                 # API / Worker 启动入口
│   ├── configs/             # 配置文件
│   └── internal/            # 业务模块与基础设施
├── frontend/                # Vue3 前端工程
├── picture/                 # 设计文档配图
├── test/                    # Postman 接口集合
├── docker-compose.yml       # 本地完整环境编排
└── feedsystem_video_go项目设计.md
```

## 快速启动

要求：已安装 Docker Desktop / Docker Engine + Docker Compose。

```bash
docker compose up -d --build
```

访问地址：

- 前端：`http://localhost:5173`
- 后端 API：`http://localhost:8080`
- RabbitMQ 管理台：`http://localhost:15672`

RabbitMQ 默认账号：

```text
admin / password123
```

Compose 会启动 `mysql`、`redis`、`rabbitmq`、`backend`、`worker`、`frontend`。容器内后端配置使用 `backend/configs/config.docker.yaml`。

## 本地开发

只用 Docker 启动依赖：

```bash
docker compose up -d mysql redis rabbitmq
```

启动后端 API：

```bash
cd backend
CONFIG_PATH=configs/config.compose-local.yaml go run ./cmd
```

启动 Worker：

```bash
cd backend
CONFIG_PATH=configs/config.compose-local.yaml go run ./cmd/worker
```

启动前端：

```bash
cd frontend
npm install
npm run dev
```

前端默认通过 Vite 代理 `/api` 到 `http://127.0.0.1:8080`。

## 配置说明

项目提供三类配置：

- `backend/configs/config.yaml`：本机原生 MySQL `3306` 场景。
- `backend/configs/config.compose-local.yaml`：本地 Go 进程连接 Docker Compose 依赖，MySQL 端口为 `3307`。
- `backend/configs/config.docker.yaml`：容器内运行配置，服务名使用 Compose 网络中的 `mysql`、`redis`、`rabbitmq`。

如需自定义配置，可参考 `backend/configs/config.example.yaml`。

## 核心接口模块

- 账号模块：注册、登录、改名、修改密码、退出登录、用户查询。
- 视频模块：视频发布、作者视频列表、视频详情。
- 点赞模块：点赞、取消点赞、查询点赞状态。
- 评论模块：评论列表、发表评论、删除评论。
- 关注模块：关注、取关、粉丝列表、关注列表。
- Feed 模块：最新流、点赞排序流、热门榜、关注流。

详细表结构、流程图和接口说明见 [feedsystem_video_go项目设计.md](feedsystem_video_go项目设计.md)。

## 适合面试讲解的点

1. 为什么 Feed 场景需要游标分页和快照分页。
2. Redis 缓存如何处理击穿、回源和主动失效。
3. RabbitMQ 如何将互动事件和热度计算解耦。
4. MQ 或 Redis 异常时如何保证核心业务可用。
5. API 服务和 Worker 服务如何拆分部署、独立扩展。
