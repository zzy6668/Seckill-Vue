package service

import (
	"context"
	"errors"
	"go.uber.org/zap"
	"seckill_go/db"
	"seckill_go/rabbitmq"
	"seckill_go/utils"
	"strconv"
)

// ErrProductNotFound 自定义错误
var (
	ErrProductNotFound = errors.New("商品不存在")
)

// ReduceProductStock 扣减商品库存
func ReduceProductStock(ctx context.Context, productID uint, id string) error {
	stock, err := db.DecrStock(ctx, uint64(productID), 1)
	if err != nil {
		return err
	}

	if !stock {
		utils.Logger.Error("库存不足")
	} else {
		utils.Logger.Info("库存扣减成功")
		err := PublishOrderCreationMsg(id, strconv.Itoa(int(productID)))
		if err != nil {
			return err
		}
	}
	return nil
}

// PublishOrderCreationMsg 发送订单创建消息
func PublishOrderCreationMsg(id string, productId string) error {
	utils.Logger.Info(productId)
	rmq, err := rabbitmq.GetInstance()
	if err != nil {
		return err
	}
	// 直接发送到队列（使用默认交换机）
	queueName := "seckill_queue"
	message := []byte(id + ":" + productId)

	// 先声明队列（如果不存在的话）
	if err := rmq.DeclareQueue(queueName); err != nil {
		utils.Logger.Error("声明队列失败", zap.Error(err))
		return err
	}

	// 发送消息到队列
	if err := rmq.SendToQueue(queueName, message); err != nil {
		utils.Logger.Error("发送消息失败", zap.Error(err))
		return err
	}
	return nil
}

// GetProductList 获取所有商品列表
func GetProductList(ctx context.Context) ([]map[string]interface{}, error) {
	ids, err := db.GetAllProductIDs()
	if err != nil {
		utils.Logger.Error("获取所有商品ID失败", zap.Error(err))
		return nil, err
	}
	return GetProductInfo(ctx, ids)
}

// GetProductInfo 先查缓存，缓存未命中则查库并同步到缓存
// ids: 需要查询的商品ID列表
func GetProductInfo(ctx context.Context, ids []uint64) ([]map[string]interface{}, error) {
	utils.Logger.Info("处理获取指定商品信息请求", zap.Int("id_count", len(ids)))

	// 检查输入ID是否有效
	if len(ids) == 0 {
		utils.Logger.Warn("未提供有效的商品ID列表")
		return nil, errors.New("无效的商品ID列表")
	}

	// 调用数据库层获取商品列表
	productList, err := db.GetProductList(ctx, ids)
	if err != nil {
		utils.Logger.Error("获取商品信息失败", zap.Error(err))
		return nil, err // 返回数据库错误
	}

	// 检查是否有商品数据返回
	if len(productList) == 0 {
		utils.Logger.Warn("未找到任何商品", zap.Any("ids", ids))
		return nil, ErrProductNotFound // 返回自定义的“商品不存在”错误
	}

	// 记录成功获取的商品数量
	utils.Logger.Info("成功获取商品信息",
		zap.Int("requested_count", len(ids)),
		zap.Int("returned_count", len(productList)))

	return productList, nil
}
