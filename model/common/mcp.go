package common

// QueryOrderInput 定义了 query_order 工具的输入结构。
// 使用 jsonschema 标签为 LLM 提供清晰的字段描述。
type QueryOrderInput struct {
	OrderID string `json:"order_id" jsonschema:"唯一的订单ID。"`
}

// QueryOrderOutput 定义了 query_order 工具的最终结构化输出。
// 由于此工具通过通知流式传输详细信息，因此最终输出仅包含摘要状态。
type QueryOrderOutput struct {
	Status  string `json:"status" jsonschema:"最终查询状态"`
	Message string `json:"message" jsonschema:"最终摘要信息"`
}

// OrderProgressData 是用于订单查询期间进度通知的载荷结构。
// 它将被JSON编码并作为标准进度通知的 `Message` 字段内容发送。
type OrderProgressData struct {
	Step    string      `json:"step"`
	Data    interface{} `json:"data,omitempty"`
	Message string      `json:"message,omitempty"`
}