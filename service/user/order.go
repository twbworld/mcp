package user

import (
	"context"
	"encoding/json"
	"fmt"

	"gitee.com/taoJie_1/mall-mcp/global"
	"gitee.com/taoJie_1/mall-mcp/internal/mall"
	"gitee.com/taoJie_1/mall-mcp/model/common"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type OrderService interface {
	// QueryOrder 查询订单并构建响应。
	QueryOrder(context.Context, common.QueryOrderRequest) (*mcp.CallToolResult, any, error)
}

type orderService struct {
	mallClient mall.Client
}

func NewOrderService(mallClient mall.Client) OrderService {
	return &orderService{
		mallClient: mallClient,
	}
}

func (s *orderService) QueryOrder(ctx context.Context, input common.QueryOrderRequest) (*mcp.CallToolResult, any, error) {
	orderDetails, err := s.mallClient.QueryOrder(ctx, input.OrderID)
	if err != nil {
		// 直接返回错误, 由 go-sdk 框架处理
		return nil, nil, err
	}

	orderDetailsJSON, err := json.MarshalIndent(orderDetails, "", "  ")
	var contentText string
	if err != nil {
		contentText = fmt.Sprintf("订单 %s 详情: %+v", input.OrderID, *orderDetails)
		global.Log.Errorf("序列化订单详情为JSON失败，将回退到普通格式: %v; 数据:%s", err, contentText)
	} else {
		contentText = fmt.Sprintf("订单 %s 详情:\n```json\n%s\n```", input.OrderID, string(orderDetailsJSON))
	}

	result := &mcp.CallToolResult{
		StructuredContent: orderDetails,
		Content: []mcp.Content{
			&mcp.TextContent{Text: contentText},
		},
	}

	return result, nil, nil
}
