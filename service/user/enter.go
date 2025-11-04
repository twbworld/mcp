package user

import (
	"gitee.com/taoJie_1/mall-mcp/global"
	"gitee.com/taoJie_1/mall-mcp/internal/mall"
)

type ServiceGroup struct {
	Validator    Validator
	OrderService OrderService
	GoodsService GoodsService
}

func NewServiceGroup(mallClient mall.Client) ServiceGroup {
	return ServiceGroup{
		Validator:    &validator{},
		OrderService: NewOrderService(mallClient, global.RedisClient),
		GoodsService: NewGoodsService(mallClient, global.RedisClient),
	}
}
