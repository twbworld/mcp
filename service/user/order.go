package user

import (
	"context"

	"gitee.com/taoJie_1/mall-mcp/internal/mall"
	"gitee.com/taoJie_1/mall-mcp/model/common"
	serviceCommon "gitee.com/taoJie_1/mall-mcp/service/common"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type OrderService interface {
	// QueryOrder 查询订单并构建响应。
	QueryOrder(context.Context, *mcp.CallToolRequest, common.QueryOrderRequest) (*mcp.CallToolResult, any, error)
}

type orderService struct {
	mallClient mall.Client
	entityName string
}

func NewOrderService(mallClient mall.Client) OrderService {
	return &orderService{
		mallClient: mallClient,
		entityName: "订单",
	}
}

func (o *orderService) QueryOrder(ctx context.Context, req *mcp.CallToolRequest, input common.QueryOrderRequest) (*mcp.CallToolResult, any, error) {
	orderDetails, err := o.mallClient.QueryOrder(ctx, input.OrderID)
	if err != nil {
		// 将底层错误转换为对LLM友好的业务级错误响应
		return serviceCommon.BuildMcpErrorResponse(o.entityName, err)
	}

	return serviceCommon.BuildMcpSuccessResponse(ctx, req, o.entityName, input.OrderID, orderDetails)
}
