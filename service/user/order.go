package user

import (
	"context"
	"errors"
	"fmt"

	"gitee.com/taoJie_1/mall-mcp/internal/mall"
	"gitee.com/taoJie_1/mall-mcp/internal/redis"
	"gitee.com/taoJie_1/mall-mcp/model/common"
	serviceCommon "gitee.com/taoJie_1/mall-mcp/service/common"
	"gitee.com/taoJie_1/mall-mcp/utils"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type OrderService interface {
	// QueryOrder 查询订单并构建响应。
	QueryOrder(context.Context, *mcp.CallToolRequest, common.QueryOrderRequest) (*mcp.CallToolResult, any, error)
}

type orderService struct {
	mallClient  mall.Client
	redisClient redis.Service
	entityName  string
	cacheTTL    int64
}

func NewOrderService(mallClient mall.Client, redisClient redis.Service) OrderService {
	return &orderService{
		mallClient:  mallClient,
		redisClient: redisClient,
		entityName:  "订单",
		cacheTTL:    300,
	}
}

func (o *orderService) QueryOrder(ctx context.Context, req *mcp.CallToolRequest, input common.QueryOrderRequest) (*mcp.CallToolResult, any, error) {
	// 处理 UserID (可选)
	var userID int64
	var err error
	if input.UserID != "" {
		if userID, err = utils.CorrectFromStringOrNumber(input.UserID); err != nil {
			return serviceCommon.BuildMcpErrorResponse(o.entityName, fmt.Errorf("无效的用户ID格式: %v", err))
		}
	}

	if err := ValidateOrderID(input.OrderID); err != nil {
		return serviceCommon.BuildMcpErrorResponse(o.entityName, err)
	}

	var orderDetails common.OrderResponse
	// 信息缓存
	cacheKey := fmt.Sprintf("%s%s:%d", redis.KeyPrefixCacheOrder, input.OrderID, userID)

	fetcher := func() (any, error) {
		return o.mallClient.QueryOrder(ctx, input.OrderID, userID)
	}

	err = serviceCommon.FetchWithCache(ctx, o.redisClient, &orderDetails, cacheKey, o.cacheTTL, fetcher)

	if err != nil {
		if err == redis.ErrNil {
			return serviceCommon.BuildMcpErrorResponse(o.entityName, errors.New("订单不存在"))
		}
		return serviceCommon.BuildMcpErrorResponse(o.entityName, err)
	}

	return serviceCommon.BuildAndStreamMcpSuccessResponse(ctx, req, o.entityName, input.OrderID, &orderDetails)
}
