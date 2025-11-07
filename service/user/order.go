package user

import (
	"context"
	"errors"

	"gitee.com/taoJie_1/mall-mcp/internal/mall"
	"gitee.com/taoJie_1/mall-mcp/internal/redis"
	"gitee.com/taoJie_1/mall-mcp/model/common"
	serviceCommon "gitee.com/taoJie_1/mall-mcp/service/common"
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
	//后期需要从ChatSessionToken中解析出user_id!!!!!!!!!!!!!!!!!!!!!!
	if err := ValidateOrderID(input.OrderID); err != nil {
		return serviceCommon.BuildMcpErrorResponse(o.entityName, err)
	}

	var orderDetails common.OrderResponse
	cacheKey := redis.KeyPrefixCacheOrder + input.OrderID

	fetcher := func() (any, error) {
		return o.mallClient.QueryOrder(ctx, input.OrderID)
	}

	err := serviceCommon.FetchWithCache(ctx, o.redisClient, &orderDetails, cacheKey, o.cacheTTL, fetcher)

	if err != nil {
		if err == redis.ErrNil {
			return serviceCommon.BuildMcpErrorResponse(o.entityName, errors.New("订单不存在"))
		}
		return serviceCommon.BuildMcpErrorResponse(o.entityName, err)
	}

	return serviceCommon.BuildAndStreamMcpSuccessResponse(ctx, req, o.entityName, input.OrderID, &orderDetails)
}