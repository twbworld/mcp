package user

import (
	"errors"
	"strings"
)

// ValidateGoodsID 验证商品ID是否有效
func ValidateGoodsID(goodsID int64) error {
	if goodsID <= 0 {
		return errors.New("无效的商品ID")
	}
	return nil
}
// ValidateGoodsID 验证用户ID是否有效
func ValidateUserID(userID int64) error {
	if userID <= 0 {
		return errors.New("无效的用户ID")
	}
	return nil
}

// ValidateOrderID 验证订单ID是否有效
func ValidateOrderID(orderID string) error {
	if strings.TrimSpace(orderID) == "" {
		return errors.New("无效的订单ID")
	}
	return nil
}
