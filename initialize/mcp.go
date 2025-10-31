package initialize

import (
	"gitee.com/taoJie_1/mall-mcp/global"
	"gitee.com/taoJie_1/mall-mcp/service/user"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// InitMCP 初始化 MCP 服务器并注册所有工具。
func InitMCP() *mcp.Server {
	// 根据 MCP 规范，工具名称建议使用蛇形命名法（snake_case），以提高LLM的识别和调用效果。
	toolName := "query_order"

	// 创建一个新的 MCP 服务器实例。
	server := mcp.NewServer(&mcp.Implementation{
		Name:    global.Config.ProjectName,
		Version: global.Version,
	}, nil) // capabilities 设为 nil，表示使用默认能力。

	// 注册 `query_order` 工具。
	// go-sdk 会自动根据 `QueryOrderTool` 函数的输入输出结构和 `jsonschema` 标签生成工具的 schema。
	// 这里的 `Description` 将在 `tools/list` 响应中提供给客户端，作为 LLM 理解工具功能的依据。
	mcp.AddTool(server,
		&mcp.Tool{
			Name:        toolName,
			Description: "根据订单号查询单个订单的详细信息。此接口采用流式响应，会分块返回订单基本信息、物流信息等。",
		},
		user.QueryOrderTool,
	)

	global.Log.Info("MCP 服务器已初始化并注册工具: ", toolName)
	return server
}
