package common

import "encoding/json"

// QueryOrderRequest 定义了查询订单工具的输入参数
// `jsonschema` 标签用于 modelcontextprotocol/go-sdk ,为 Agent 提供参数描述
type QueryOrderRequest struct {
	OrderID json.Number `json:"order_id" jsonschema:"唯一的订单ID,required"`
	UserID  json.Number `json:"user_id" jsonschema:"唯一的用户ID"`
}

// QueryOrderListRequest 定义了查询订单列表工具的输入参数
type QueryOrderListRequest struct {
	PageNo   int         `json:"page_no" jsonschema:"页码"`
	PageSize int         `json:"page_size" jsonschema:"每页条数"`
	UserID   json.Number `json:"user_id,omitempty" jsonschema:"用户编号"`
	Mobile   string      `json:"mobile,omitempty" jsonschema:"用户手机号"`
	OrderNo  string      `json:"order_no,omitempty" jsonschema:"订单号"`
	Status   json.Number `json:"status,omitempty" jsonschema:"订单状态: 0=待支付, 1=已支付, 2=已关闭, 3=已退款"`
}

// QueryGoodsRequest 定义了查询商品工具的输入参数
type QueryGoodsRequest struct {
	GoodsID json.Number `json:"goods_id" jsonschema:"唯一的商品ID,required"`
}

// QueryUserRequest 定义了查询用户工具的输入参数
type QueryUserRequest struct {
	UserID json.Number `json:"user_id" jsonschema:"唯一的用户ID,required"`
}
