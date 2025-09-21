package service

import (
	"errors"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
	"seckill_go/db"
	"seckill_go/model"
	"seckill_go/utils"
)

// ErrUserExists 自定义错误
var (
	ErrUserExists = errors.New("用户已存在")     // 用户已存在错误
	ErrUserLogin  = errors.New("用户帐号或密码错误") // 用户帐号或密码错误
)

func Register(user model.User) error {
	// 检查用户是否已存在
	exists, err := db.CheckUserPhone(user.Phone)
	if err != nil {
		utils.Logger.Error("用户检查过程中出错", zap.Error(err))
		return err // 数据库错误（非业务错误）
	}
	if exists != 0 {
		utils.Logger.Warn("用户已存在", zap.String("phone", user.Phone))
		return ErrUserExists // 返回自定义的“用户已存在”错误
	}
	// 加密密码
	hashed, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		utils.Logger.Error("加密密码失败", zap.Error(err))
		return err // 加密错误（非业务错误）
	}
	user.Password = string(hashed)
	// 创建用户
	id, err := db.CreateUser(&user)
	if err != nil || id == 0 {
		utils.Logger.Error("用户创建过程中出错", zap.Error(err))
		return err // 数据库错误（非业务错误）
	}
	utils.Logger.Info("用户注册成功",
		zap.String("username", user.Username),
		zap.String("phone", user.Phone),
		zap.Uint("id", id))
	return nil
}

func Login(user model.User) (uint, error) {
	// 检查用户是否存在
	id, err := db.CheckUserPhone(user.Phone)
	if err != nil {
		utils.Logger.Error("用户检查过程中出错", zap.Error(err))
		return 0, err // 数据库错误（非业务错误）
	}
	if id == 0 {
		utils.Logger.Warn("用户不存在", zap.String("phone", user.Phone))
		return 0, ErrUserLogin // 返回账号或密码错误
	}

	// 验证密码
	exists, err := db.CheckUserPassword(user.Phone, user.Password)
	if err != nil && exists == false {
		utils.Logger.Error("用户账号或密码错误", zap.Error(err))
		return 0, ErrUserLogin // 返回账号或密码错误
	}
	utils.Logger.Info("密码验证成功",
		zap.String("phone", user.Phone),
		zap.String("username", user.Username))
	return id, nil
}
