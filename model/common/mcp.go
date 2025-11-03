package common

// QueryOrderInput 定义了 query_order 工具的输入结构。
// 使用 jsonschema 标签为 LLM 提供清晰的字段描述。
type QueryOrderInput struct {
	OrderID string `json:"order_id" jsonschema:"唯一的订单ID。"`
}

// QueryOrderOutput 定义了 query_order 工具的最终结构化输出。
// 现在它将直接包含完整的订单详情，不再是摘要。
type QueryOrderOutput struct {
	Title           string  `json:"title" jsonschema:"订单标题"`
	Desc            string  `json:"desc" jsonschema:"订单描述"`
	OrderPrice      float64 `json:"order_price" jsonschema:"订单价格"`
	ShippingAddress string  `json:"shipping_address" jsonschema:"收货地址"`
	OrderStatus     string  `json:"order_status" jsonschema:"订单状态"`
}