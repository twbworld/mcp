package user

import (
	"context"
	"errors"
	"strconv"

	"gitee.com/taoJie_1/mall-mcp/internal/mall"
	"gitee.com/taoJie_1/mall-mcp/internal/redis"
	"gitee.com/taoJie_1/mall-mcp/model/common"
	serviceCommon "gitee.com/taoJie_1/mall-mcp/service/common"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type GoodsService interface {
	// QueryGoods 查询商品并构建响应。
	QueryGoods(context.Context, *mcp.CallToolRequest, common.QueryGoodsRequest) (*mcp.CallToolResult, any, error)
}

type goodsService struct {
	mallClient  mall.Client
	redisClient redis.Service
	entityName  string
}

func NewGoodsService(mallClient mall.Client, redisClient redis.Service) GoodsService {
	return &goodsService{
		mallClient:  mallClient,
		redisClient: redisClient,
		entityName:  "商品",
	}
}

func (s *goodsService) QueryGoods(ctx context.Context, req *mcp.CallToolRequest, input common.QueryGoodsRequest) (*mcp.CallToolResult, any, error) {
	if err := ValidateGoodsID(input.GoodsID); err != nil {
		return serviceCommon.BuildMcpErrorResponse(s.entityName, err)
	}
	goodsIDStr := strconv.FormatInt(input.GoodsID, 10)
	var goodDetails common.GoodsResponse
	cacheKey := redis.KeyPrefixCacheGood + goodsIDStr

	fetcher := func() (any, error) {
		return s.mallClient.QueryGoods(ctx, input.GoodsID)
	}

	err := serviceCommon.FetchWithCache(ctx, s.redisClient, &goodDetails, cacheKey, 0, fetcher)

	if err != nil {
		if err == redis.ErrNil {
			return serviceCommon.BuildMcpErrorResponse(s.entityName, errors.New("商品不存在"))
		}
		return serviceCommon.BuildMcpErrorResponse(s.entityName, err)
	}

	return serviceCommon.BuildMcpSuccessResponse(ctx, req, s.entityName, goodsIDStr, &goodDetails)
}
