package user

import (
	"context"
	"strconv"

	"gitee.com/taoJie_1/mall-mcp/internal/mall"
	"gitee.com/taoJie_1/mall-mcp/internal/redis"
	"gitee.com/taoJie_1/mall-mcp/model/common"
	serviceCommon "gitee.com/taoJie_1/mall-mcp/service/common"
	"gitee.com/taoJie_1/mall-mcp/utils"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type UserService interface {
	// QueryUser 查询用户并构建响应。
	QueryUser(context.Context, *mcp.CallToolRequest, common.QueryUserRequest) (*mcp.CallToolResult, any, error)
}

type userService struct {
	mallClient  mall.Client
	redisClient redis.Service
	entityName  string
	cacheTTL    int64
}

func NewUserService(mallClient mall.Client, redisClient redis.Service) UserService {
	return &userService{
		mallClient:  mallClient,
		redisClient: redisClient,
		entityName:  "用户",
		cacheTTL:    300,
	}
}

func (u *userService) QueryUser(ctx context.Context, req *mcp.CallToolRequest, input common.QueryUserRequest) (*mcp.CallToolResult, any, error) {
	var UserDetails common.OrderResponse
	userID, err := utils.CorrectFromStringOrNumber(input.UserID)
	if err != nil {
		return serviceCommon.BuildMcpErrorResponse(u.entityName, err)
	}
	userIDStr := strconv.FormatInt(userID, 10)
	return serviceCommon.BuildAndStreamMcpSuccessResponse(ctx, req, u.entityName, userIDStr, &UserDetails)
}
