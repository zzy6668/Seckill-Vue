秒杀系统（Go 后端）运行指南

本项目为后端服务，依赖 MySQL、Redis、RabbitMQ。支持两种运行模式：
- 开发模式：本机直跑后端，容器仅跑 Redis/RabbitMQ（你当前使用的方式）
- 全容器模式：一条命令为他人拉起 MySQL/Redis/RabbitMQ/后端

1. 环境要求
- Go 1.20+
- Docker 与 Docker Compose
- Windows 用户建议使用 PowerShell 或 CMD

2. 目录与关键文件
- config.yaml：本机直跑后端使用的配置（连接宿主机端口，如 MySQL 3307、Redis/RabbitMQ localhost）
- config.docker.yaml：全容器模式下，容器内使用的配置（通过服务名互联，如 mysql/redis/rabbitmq）
- docker-compose.yml：
  - 默认仅启动 redis、rabbitmq
  - 使用 --profile all 时，额外启动 mysql、app（后端容器）

3. 运行方式 A：本机直跑后端（推荐开发）
1) 启动依赖（仅 Redis、RabbitMQ）
  docker compose up -d
2) 确认你已有 MySQL 容器在 3307（可选自检）
  docker ps --filter name=mysql_seckill
3) 运行后端
  go run main.go
看到日志包含“数据库初始化成功”“Redis connected successfully”“服务启动，监听端口 :8080”即正常。
4) 验证接口（根路径 "/" 返回 404 正常）
  curl http://localhost:8080/api/product/list
5) RabbitMQ 管理页
- 打开 http://localhost:15672
- 账号/密码：ez/123456
- 若登录失败（用户不存在/未授权），执行：
  docker exec -it rabbitmq_seckill rabbitmqctl add_user ez 123456
  docker exec -it rabbitmq_seckill rabbitmqctl change_password ez 123456
  docker exec -it rabbitmq_seckill rabbitmqctl set_user_tags ez administrator
  docker exec -it rabbitmq_seckill rabbitmqctl set_permissions -p / ez ".*" ".*" ".*"
说明：config.yaml 里默认 DSN 为 root:123456@tcp(127.0.0.1:3307)/seckill?...，请确保你的本机有名为 mysql_seckill 的容器映射到 3307（或按需修改端口）。

4. 运行方式 B：全容器一键运行（交付他人）
1) 一次性启动（含 MySQL/Redis/RabbitMQ/后端）
  docker compose --profile all up -d --build
2) 查看后端日志
  docker logs seckill_app --tail 200
3) 验证接口
  curl http://localhost:8080/api/product/list
容器内后端读取的是 config.docker.yaml，通过服务名互联：
- MySQL：mysql:3306
- Redis：redis:6379
- RabbitMQ：rabbitmq:5672（管理端口 15672）

5. 初始化与常用接口
- 用户注册：POST /api/user/register
- 用户登录：POST /api/user/login
- 商品列表：GET /api/product/list
- 秒杀下单：POST /api/product/seckill
初始化商品数据（示例，任选其一）：
  INSERT INTO products (name, price, stock) VALUES ('测试商品A', 99.9, 100);
- 本机直连（宿主机）：使用你的 MySQL 客户端连 127.0.0.1:3307，执行上述 SQL
- 容器内执行：
  docker exec -it mysql_seckill mysql -uroot -p123456 -e "INSERT INTO seckill.products (name, price, stock) VALUES ('测试商品A', 99.9, 100);"

6. 前端对接
- 后端仅提供 API，不处理根路径。前端基址应指向 http://localhost:8080，所有请求以 /api 开头。
- CORS 允许来源在 router/router.go 中配置，当前允许 http://localhost:5175。如前端端口不同，请修改 AllowOrigins 并重启后端。

7. 常见问题排查
- 访问 http://localhost:8080/ 返回 404：正常。请访问 /api/...
- RabbitMQ 登录失败：确保 ez/123456 用户已创建并授权（见上方命令）
- 容器重名/端口冲突：
  - 报错包含 is already in use：已有同名容器在运行，删除或改名后再起
  - 查看：docker ps -a，删除：docker rm -f <容器名>
- MySQL 连接失败：
  - 本机直跑请确认 config.yaml DSN 指向 127.0.0.1:3307
  - 全容器模式请确保使用 mysql:3306（服务名）
- 查看日志：
  - 后端（容器）：docker logs seckill_app --tail 200
  - Redis：docker logs redis_seckill --tail 200
  - RabbitMQ：docker logs rabbitmq_seckill --tail 200

8. 清理与重启
- 重启依赖容器：docker compose restart
- 停止容器：docker compose down
- 重新构建后端镜像（全容器）：docker compose --profile all up -d --build

9. 说明与约定
- 表结构由 GORM 自动迁移创建（model 目录）。
- 自动迁移不会插入初始商品数据，需要手工插入或编写初始化脚本。
- 项目日志使用 zap，日志级别在配置文件中可调（info/warn/error/silent）。

切换模式：
- 开发（本机直跑）：docker compose up -d + go run main.go
- 交付（全容器）：docker compose --profile all up -d --build



