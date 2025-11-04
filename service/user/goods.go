package user

import (
	"context"

	"gitee.com/taoJie_1/mall-mcp/internal/mall"
	"gitee.com/taoJie_1/mall-mcp/model/common"
	serviceCommon "gitee.com/taoJie_1/mall-mcp/service/common"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type GoodsService interface {
	// QueryGoods 查询商品并构建响应。
	QueryGoods(context.Context, *mcp.CallToolRequest, common.QueryGoodsRequest) (*mcp.CallToolResult, any, error)
}

type goodsService struct {
	mallClient mall.Client
	entityName string
}

func NewGoodsService(mallClient mall.Client) GoodsService {
	return &goodsService{
		mallClient: mallClient,
		entityName: "商品",
	}
}

func (s *goodsService) QueryGoods(ctx context.Context, req *mcp.CallToolRequest, input common.QueryGoodsRequest) (*mcp.CallToolResult, any, error) {
	goodDetails, err := s.mallClient.QueryGoods(ctx, input.GoodsID)
	if err != nil {
		// 将底层错误转换为对LLM友好的业务级错误响应
		return serviceCommon.BuildMcpErrorResponse(s.entityName, err)
	}

	return serviceCommon.BuildMcpSuccessResponse(ctx, req, s.entityName, input.GoodsID, goodDetails)
}
