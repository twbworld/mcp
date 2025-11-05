package user

import "errors"

// ValidateGoodsID 验证商品ID是否有效
func ValidateGoodsID(goodsID int64) error {
	if goodsID <= 0 {
		return errors.New("无效的商品ID")
	}
	return nil
}