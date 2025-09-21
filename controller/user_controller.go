package controller

import (
	"bytes"
	"errors"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"io"
	"net/http"
	"seckill_go/model"
	"seckill_go/service"
	"seckill_go/utils"
	"strconv"
)

// RegisterHandler 处理用户注册请求
func RegisterHandler(c *gin.Context) {
	utils.Logger.Info("处理用户注册请求")
	var user model.User
	// 尝试绑定并验证数据
	if err := c.ShouldBindJSON(&user); err != nil {
		// 记录错误详情和原始请求体
		utils.Logger.Warn("注册请求数据无效",
			zap.String("error", err.Error()),
		)
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "无效的注册数据：" + err.Error(),
		})
		return
	}
	utils.Logger.Info("用户注册数据验证成功",
		zap.String("username", user.Username),
		zap.String("phone", user.Phone),
	)
	if err := service.Register(user); err != nil {
		utils.Logger.Error("用户注册失败", zap.Error(err))
		switch {
		case errors.Is(err, service.ErrUserExists):
			// 用户已存在：返回 409 Conflict（资源冲突）
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		default:
			// 其他错误（如数据库异常）：返回 500 服务器错误
			c.JSON(http.StatusInternalServerError, gin.H{"error": "服务器内部错误"})
		}
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "注册成功"})
}

// LoginHandler 处理用户登录请求
func LoginHandler(c *gin.Context) {
	utils.Logger.Info("处理用户登录请求")
	// 读取原始请求体（io.ReadAll 兼容 io.Reader 接口）
	bodyBytes, err := io.ReadAll(c.Request.Body)
	if err != nil {
		utils.Logger.Error("读取请求体失败", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "服务器内部错误"})
		return
	}
	// 由于请求体只能读取一次，需将内容写回，避免后续操作读取失败
	c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
	var user model.User
	// 尝试绑定并验证数据
	if err := c.ShouldBindJSON(&user); err != nil {
		// 记录错误详情和原始请求体
		utils.Logger.Warn("登录请求数据无效",
			zap.String("error", err.Error()),
			zap.String("request_body", string(bodyBytes)), // 使用读取到的请求体
		)
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "无效的登录数据：" + err.Error(),
		})
		return
	}
	utils.Logger.Info("用户登录数据验证成功",
		zap.String("username", user.Username),
		zap.String("phone", user.Phone),
	)
	id, err := service.Login(user)
	if err != nil {
		utils.Logger.Error("用户登录失败", zap.Error(err))
		switch {
		case errors.Is(err, service.ErrUserLogin):
			// 用户账号或密码错误：返回 401 Unauthorized（认证失败）
			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		default:
			// 其他错误（如数据库异常）：返回 500 服务器错误
			c.JSON(http.StatusInternalServerError, gin.H{"error": "服务器内部错误"})
			return
		}
	}
	c.SetCookie("user_id", strconv.Itoa(int(id)), 3600, "/", "localhost", false, true)
	c.JSON(http.StatusOK, gin.H{"message": "登录成功"})
}
