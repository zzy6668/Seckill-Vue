package controller

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"net/http"
	"seckill_go/service"
	"seckill_go/utils"
	"strconv"
)

// GetProductListHandler 获取商品列表请求
func GetProductListHandler(c *gin.Context) {
	products, err := service.GetProductList(c)
	if err != nil {
		utils.Logger.Error("获取商品列表失败", zap.Error(err))
		c.JSON(500, gin.H{
			"code":    500,
			"message": "无法获取商品列表",
			"error":   err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "success",
		"data":    products,
	})
}

// SeckillHandler 秒杀请求
func SeckillHandler(c *gin.Context) {
	id, err := c.Cookie("user_id")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "用户未登录"})
		return
	}
	type SeckillRequest struct {
		ProductId uint `json:"productId"`
	}
	var req SeckillRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}
	utils.Logger.Info("处理秒杀请求，商品id:" + strconv.Itoa(int(req.ProductId)))
	err = service.ReduceProductStock(c, req.ProductId, id)
	if err != nil {
		return
	}
}
