package user

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// ValidateGoodsID 验证商品ID是否有效
func ValidateGoodsID(goodsID int64) error {
	if goodsID <= 0 {
		return errors.New("无效的商品ID")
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

// CorrectGoodsIDFromStringOrNumber 尝试将json.Number形式的商品ID转换为有效的int64
func CorrectGoodsIDFromStringOrNumber(id json.Number) (int64, error) {
	goodsID, err := id.Int64()
	if err != nil {
		// 如果直接转Int64失败，尝试先转为字符串再解析
		goodsID, err = strconv.ParseInt(id.String(), 10, 64)
		if err != nil {
			return 0, fmt.Errorf("无效的商品ID格式: '%s'", id)
		}
	}
	return goodsID, nil
}
