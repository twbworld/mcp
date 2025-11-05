package user

import (
	"gitee.com/taoJie_1/mall-mcp/global"
	"gitee.com/taoJie_1/mall-mcp/internal/mall"
)

type ServiceGroup struct {
	OrderService OrderService
	GoodsService GoodsService
}

func NewServiceGroup(mallClient mall.Client) ServiceGroup {
	return ServiceGroup{
		OrderService: NewOrderService(mallClient, global.RedisClient),
		GoodsService: NewGoodsService(mallClient, global.RedisClient),
	}
}
