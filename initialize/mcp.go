package initialize

import (
	"context"

	"gitee.com/taoJie_1/mall-mcp/global"
	"gitee.com/taoJie_1/mall-mcp/model/common"
	"gitee.com/taoJie_1/mall-mcp/service"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// InitMCP 初始化 MCP 服务器并注册所有工具。
func InitMCP() *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{
		Name:    global.Config.ProjectName,
		Version: global.Version,
	}, nil)

	mcp.AddTool(server,
		&mcp.Tool{
			// MCP 规范使用蛇形命名法
			Name: "query_goods",
			// 将在 `tools/list` 中响应，帮助 LLM 理解功能。
			Description: "根据商品ID查询单个商品的详细信息。",
		},
		// modelcontextprotocol/go-sdk 会根据函数的输入输出结构和 `jsonschema` 标签, 生成能力说明
		func(ctx context.Context, req *mcp.CallToolRequest, input common.QueryGoodsRequest) (*mcp.CallToolResult, any, error) {
			global.Log.Infof("MCP工具调用: %s, 参数: %+v", req.Params.Name, input)
			return service.Service.UserServiceGroup.GoodsService.QueryGoods(ctx, req, input)
		},
	)

	mcp.AddTool(server,
		&mcp.Tool{
			Name:        "query_order",
			Description: "根据订单号查询单个订单的详细信息。",
		},
		func(ctx context.Context, req *mcp.CallToolRequest, input common.QueryOrderRequest) (*mcp.CallToolResult, any, error) {
			global.Log.Infof("MCP工具调用: %s, 参数: %+v", req.Params.Name, input)
			return service.Service.UserServiceGroup.OrderService.QueryOrder(ctx, req, input)
		},
	)

	mcp.AddTool(server,
		&mcp.Tool{
			Name:        "query_order_list",
			Description: "查询订单列表，支持分页和按状态、用户手机号等条件筛选。",
		},
		func(ctx context.Context, req *mcp.CallToolRequest, input common.QueryOrderListRequest) (*mcp.CallToolResult, any, error) {
			global.Log.Infof("MCP工具调用: %s, 参数: %+v", req.Params.Name, input)
			return service.Service.UserServiceGroup.OrderService.QueryOrderList(ctx, req, input)
		},
	)

	mcp.AddTool(server,
		&mcp.Tool{
			Name:        "query_user",
			Description: "根据用户ID查询用户信息。",
		},
		func(ctx context.Context, req *mcp.CallToolRequest, input common.QueryUserRequest) (*mcp.CallToolResult, any, error) {
			global.Log.Infof("MCP工具调用: %s, 参数: %+v", req.Params.Name, input)
			return service.Service.UserServiceGroup.UserService.QueryUser(ctx, req, input)
		},
	)

	global.Log.Info("MCP 服务器已初始化并注册工具")
	return server
}

/*
mcp协议要求客户端(Agent)请求三次:
1. 建立连接与能力协商:
{
    "method": "initialize",
    "params": {
        "protocolVersion": "2025-06-18",
        "capabilities": {
            "roots": {
                "listChanged": true
            }
        },
        "clientInfo": {
            "name": "gemini-cli-mcp-client",
            "version": "0.0.1"
        }
    },
    "jsonrpc": "2.0",
    "id": 0
}
mcp返回:
{
    "jsonrpc": "2.0",
    "id": 0,
    "result": {
        "capabilities": {
            "logging": {},
            "tools": {
                "listChanged": true
            }
        },
        "protocolVersion": "2025-06-18",
        "serverInfo": {
            "name": "mall-mcp",
            "version": ""
        }
    }
}

2. 确认客户端就绪, mcp只需空返回: `{ "method": "notifications/initialized", "jsonrpc": "2.0" }`

3. 发现可用工具: `{ "method": "tools/list", "params": {}, "jsonrpc": "2.0", "id": 1 }`
mcp返回:
{
    "jsonrpc": "2.0",
    "id": 1,
    "result": {
        "tools": [
            {
                "name": "query_order",
                "description": "根据订单号查询单个订单的详细信息。此接口采用传统响应模式，一次性返回所有数据。",
                "inputSchema": {
                    "type": "object",
                    "required": [
                        "order_id"
                    ],
                    "properties": {
                        "order_id": {
                            "type": "string",
                            "description": "唯一的订单ID"
                        }
                    },
                    "additionalProperties": false
                }
            }
        ]
    }
}
*/
