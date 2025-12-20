package user

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"gitee.com/taoJie_1/mall-mcp/internal/mall"
	"gitee.com/taoJie_1/mall-mcp/internal/redis"
	"gitee.com/taoJie_1/mall-mcp/model/common"
	"gitee.com/taoJie_1/mall-mcp/model/enum"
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
		rawData, err := o.mallClient.QueryOrder(ctx, input.OrderID, userID)
		if err != nil {
			return nil, err
		}
		return o.buildOrderResponse(rawData), nil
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

// buildOrderResponse 将商城原始订单数据转换为MCP标准响应格式
func (o *orderService) buildOrderResponse(rawData *common.MallOrder) *common.OrderResponse {
	// 状态转译
	statusText, ok := enum.OrderStatusMap[enum.OrderStatus(rawData.Status)]
	if !ok {
		statusText = fmt.Sprintf("未知状态(%d)", rawData.Status)
	}

	// 售后状态
	afterSaleText := "无售后"
	if val, ok := enum.AfterSaleStatusMap[rawData.AfterSaleStatus]; ok {
		afterSaleText = val
	}

	// 订单来源
	terminalText := "未知"
	if val, ok := enum.TerminalMap[rawData.Terminal]; ok {
		terminalText = val
	}

	// 支付渠道
	payChannelText := "未支付"
	if val, ok := enum.PayChannelMap[rawData.PayChannelCode]; ok {
		payChannelText = val
	} else if rawData.PayChannelCode != "" {
		payChannelText = rawData.PayChannelCode
	}

	// 订单类型
	orderTypeText := "普通订单"
	if val, ok := enum.OrderTypeMap[rawData.Type]; ok {
		orderTypeText = val
	}

	// 配送方式
	deliveryText := "未知"
	if val, ok := enum.DeliveryTypeMap[rawData.DeliveryType]; ok {
		deliveryText = val
	}

	// 时间格式化辅助函数
	formatTime := func(tsStr string) string {
		if tsStr == "" {
			return ""
		}
		if t, err := strconv.ParseInt(tsStr, 10, 64); err == nil {
			return time.Unix(t/1000, 0).Format("2006-01-02 15:04:05")
		}
		return tsStr
	}

	// 商品明细构建
	var itemsDescBuilder strings.Builder
	for i, item := range rawData.Items {
		if i > 0 {
			itemsDescBuilder.WriteString("\n------------------\n")
		}
		var skuPropsBuilder strings.Builder
		for j, prop := range item.Properties {
			if j > 0 {
				skuPropsBuilder.WriteString(", ")
			}
			skuPropsBuilder.WriteString(fmt.Sprintf("%s:%s", prop.PropertyName, prop.ValueName))
		}
		skuInfo := skuPropsBuilder.String()
		if skuInfo == "" {
			skuInfo = "默认规格"
		}
		itemsDescBuilder.WriteString(fmt.Sprintf(
			"商品名: %s\n规格: %s\n单价: %.2f元 x %d\n图片: %s",
			item.SpuName, skuInfo, float64(item.Price)/100.0, item.Count, item.PicUrl,
		))
	}

	return &common.OrderResponse{
		ID:           strconv.FormatInt(rawData.ID, 10),
		No:           rawData.No,
		Status:       statusText,
		AfterStatus:  afterSaleText,
		TotalPrice:   fmt.Sprintf("%.2f元", float64(rawData.TotalPrice)/100.0),
		PayPrice:     fmt.Sprintf("%.2f元", float64(rawData.PayPrice)/100.0),
		CreateTime:   formatTime(rawData.CreateTime),
		PayTime:      formatTime(rawData.PayTime),
		Receiver:     rawData.ReceiverName,
		Mobile:       rawData.ReceiverMobile,
		Address:      fmt.Sprintf("%s %s", rawData.ReceiverAreaName, rawData.ReceiverDetailAddress),
		BuyerName:    rawData.User.Nickname,
		Source:       terminalText,
		PayMethod:    payChannelText,
		Type:         orderTypeText,
		DeliveryType: deliveryText,
		ItemsDesc:    itemsDescBuilder.String(),
	}
}
