package user

import (
	"context"
	"errors"
	"strconv"

	"gitee.com/taoJie_1/mall-mcp/internal/mall"
	"gitee.com/taoJie_1/mall-mcp/internal/redis"
	"gitee.com/taoJie_1/mall-mcp/model/common"
	serviceCommon "gitee.com/taoJie_1/mall-mcp/service/common"
	"gitee.com/taoJie_1/mall-mcp/utils"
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
	cacheTTL    int64
}

func NewGoodsService(mallClient mall.Client, redisClient redis.Service) GoodsService {
	return &goodsService{
		mallClient:  mallClient,
		redisClient: redisClient,
		entityName:  "商品",
		cacheTTL:    0,
	}
}

func (g *goodsService) QueryGoods(ctx context.Context, req *mcp.CallToolRequest, input common.QueryGoodsRequest) (*mcp.CallToolResult, any, error) {
	goodsID, err := utils.CorrectFromStringOrNumber(input.GoodsID)
	if err != nil {
		return serviceCommon.BuildMcpErrorResponse(g.entityName, err)
	}

	if err := ValidateGoodsID(goodsID); err != nil {
		return serviceCommon.BuildMcpErrorResponse(g.entityName, err)
	}

	var goodsDetails common.GoodsResponse
	goodsIDStr := strconv.FormatInt(goodsID, 10)
	// 信息缓存
	cacheKey := redis.KeyPrefixCacheGoods + goodsIDStr

	fetcher := func() (any, error) {
		return g.mallClient.QueryGoods(ctx, goodsID)
	}

	err = serviceCommon.FetchWithCache(ctx, g.redisClient, &goodsDetails, cacheKey, g.cacheTTL, fetcher)

	if err != nil {
		if err == redis.ErrNil {
			return serviceCommon.BuildMcpErrorResponse(g.entityName, errors.New("商品不存在"))
		}
		return serviceCommon.BuildMcpErrorResponse(g.entityName, err)
	}

	return serviceCommon.BuildAndStreamMcpSuccessResponse(ctx, req, g.entityName, goodsIDStr, &goodsDetails)
}
