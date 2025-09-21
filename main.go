package main

import (
	"go.uber.org/zap"
	"log"
	"seckill_go/config"
	"seckill_go/db"
	"seckill_go/rabbitmq"
	"seckill_go/router"
	"seckill_go/utils"
)

func main() {
	// 1. 读取配置文件
	if err := config.Init(); err != nil {
		log.Fatalf("初始化配置文件失败: %v", err)
	}
	// 2. 初始化日志
	if err := utils.InitLogger(); err != nil {
		log.Fatalf("初始化日志失败: %v", err)
	}
	// 日志刷新
	defer func() {
		if err := utils.Logger.Sync(); err != nil {
			utils.Logger.Warn("日志刷新失败", zap.Error(err))
		}
	}()
	// 3. 初始化数据库
	if err := db.Init(); err != nil {
		utils.Logger.Fatal("初始化数据库失败", zap.Error(err))
	}
	// 数据库连接关闭
	defer func() {
		if err := db.Close(); err != nil {
			utils.Logger.Warn("数据库连接关闭失败", zap.Error(err))
		} else {
			utils.Logger.Info("数据库连接已正常关闭")
		}
	}()
	// 4. 初始化 Redis
	if err := db.InitRedis(); err != nil {
		utils.Logger.Fatal("初始化 Redis 失败", zap.Error(err))
	}
	// Redis 连接关闭
	defer func() {
		if err := db.CloseRedis(); err != nil {
			utils.Logger.Warn("Redis 连接关闭失败", zap.Error(err))
		} else {
			utils.Logger.Info("Redis 连接已正常关闭")
		}
	}()
	// 5. 初始化RabbitMQ
	if err := rabbitmq.Init(); err != nil {
		log.Fatalf("RabbitMQ初始化失败: %v", err)
	}
	defer func() {
		// rabbitMQ 关闭连接
		rmq, _ := rabbitmq.GetInstance()
		if rmq != nil {
			rmq.Close()
		}
	}()
	// 6. 初始化路由
	r := router.Init()
	// 7. 启动服务
	utils.Logger.Info("服务启动，监听端口 :8080")
	if err := r.Run(":8080"); err != nil {
		utils.Logger.Fatal("服务启动失败", zap.Error(err))
	}
}
