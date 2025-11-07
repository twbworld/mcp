package common

import "encoding/json"

// QueryOrderRequest 定义了查询订单工具的输入参数
// `jsonschema` 标签用于 modelcontextprotocol/go-sdk ,为 Agent 提供参数描述
type QueryOrderRequest struct {
	OrderID string `json:"order_id" jsonschema:"唯一的订单ID"`
}

// QueryGoodsRequest 定义了查询商品工具的输入参数
type QueryGoodsRequest struct {
	GoodsID json.Number `json:"goods_id" jsonschema:"唯一的商品ID"`
}
