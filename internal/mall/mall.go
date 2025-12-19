package mall

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"gitee.com/taoJie_1/mall-mcp/internal/redis"
	"gitee.com/taoJie_1/mall-mcp/model/common"
	"gitee.com/taoJie_1/mall-mcp/model/config"
	"gitee.com/taoJie_1/mall-mcp/model/enum"
)

type Client interface {
	// QueryOrder 从商城API查询订单详情
	QueryOrder(ctx context.Context, orderID string, userID int64) (*common.OrderResponse, error)
	// QueryGoods 从商城API查询商品详情
	QueryGoods(ctx context.Context, goodID int64) (*common.GoodsResponse, error)
	// QueryUser 从商城API查询用户详情
	QueryUser(ctx context.Context, userID int64) (*common.UserResponse, error)
}

type client struct {
	httpClient *http.Client
	url        string
	auth       string
}

// NewClient 创建一个新的商城API客户端实例
func NewClient(cfg config.Mall) (Client, error) {
	if cfg.Url == "" {
		return nil, fmt.Errorf("商城服务URL未配置")
	}
	if !strings.HasPrefix(cfg.Url, "http://") && !strings.HasPrefix(cfg.Url, "https://") {
		return nil, fmt.Errorf("商城服务URL格式错误，应以http://或https://开头")
	}
	return &client{
		httpClient: &http.Client{
			Timeout: time.Duration(cfg.Timeout) * time.Second,
		},
		url:  strings.TrimRight(cfg.Url, "/"),
		auth: cfg.Auth,
	}, nil
}

// doRequest 是一个通用的POST请求执行函数
func (c *client) doRequest(ctx context.Context, path string, payload, responsePtr interface{}) error {
	reqBody, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("创建请求体失败: %w", err)
	}

	mallURL := fmt.Sprintf("%s%s", c.url, path)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, mallURL, bytes.NewBuffer(reqBody))
	if err != nil {
		return fmt.Errorf("创建HTTP请求失败: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	if c.auth != "" {
		httpReq.Header.Set("Authorization", "Bearer "+c.auth)
	}

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return fmt.Errorf("调用商城API失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("商城API返回错误状态: %d, 响应: %s", resp.StatusCode, string(bodyBytes))
	}

	if err := json.NewDecoder(resp.Body).Decode(responsePtr); err != nil {
		return fmt.Errorf("解析商城API响应失败: %w", err)
	}
	return nil
}

// doGetRequest 是一个通用的GET请求执行函数，带查询参数
func (c *client) doGetRequest(ctx context.Context, path string, queryParams map[string]string, responsePtr interface{}) error {
	reqURL := fmt.Sprintf("%s%s", c.url, path)

	// 构建查询参数
	if len(queryParams) > 0 {
		params := make([]string, 0, len(queryParams))
		for k, v := range queryParams {
			params = append(params, fmt.Sprintf("%s=%s", k, v))
		}
		reqURL = fmt.Sprintf("%s?%s", reqURL, strings.Join(params, "&"))
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return fmt.Errorf("创建HTTP GET请求失败: %w", err)
	}
	if c.auth != "" {
		httpReq.Header.Set("Authorization", "Bearer "+c.auth)
	}

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return fmt.Errorf("调用商城API失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("商城API返回错误状态: %d, 响应: %s", resp.StatusCode, string(bodyBytes))
	}

	if err := json.NewDecoder(resp.Body).Decode(responsePtr); err != nil {
		return fmt.Errorf("解析商城API响应失败: %w", err)
	}
	return nil
}

func (c *client) QueryOrder(ctx context.Context, orderID string, userID int64) (*common.OrderResponse, error) {

	var apiResponse common.MallResponse[common.MallOrder]
	queryParams := map[string]string{"id": orderID, "user_id": strconv.FormatInt(userID, 10)}

	// 调用商城订单详情API
	if err := c.doGetRequest(ctx, "/app-api/trade/order/get-detail", queryParams, &apiResponse); err != nil {
		return nil, err
	}

	if apiResponse.Code != 0 {
		return nil, fmt.Errorf("[业务错误]%s", apiResponse.Msg)
	}

	if apiResponse.Data.ID == 0 {
		return nil, redis.ErrNil
	}

	// 状态转译
	statusText, ok := enum.OrderStatusMap[enum.OrderStatus(apiResponse.Data.Status)]
	if !ok {
		statusText = fmt.Sprintf("未知状态(%d)", apiResponse.Data.Status)
	}

	// 格式化时间 (假设是毫秒时间戳)
	createTimeStr := apiResponse.Data.CreateTime
	if apiResponse.Data.CreateTime != "" {
		// 尝试解析，如果是时间戳字符串
		if t, err := strconv.ParseInt(apiResponse.Data.CreateTime, 10, 64); err == nil {
			createTimeStr = time.Unix(t/1000, 0).Format("2006-01-02 15:04:05")
		}
	}

	// 构建商品摘要
	var itemsDescBuilder strings.Builder
	for i, item := range apiResponse.Data.Items {
		if i > 0 {
			itemsDescBuilder.WriteString("; ")
		}
		itemsDescBuilder.WriteString(fmt.Sprintf("%s x%d", item.SpuName, item.Count))
	}

	orderDetails := &common.OrderResponse{
		ID:         strconv.FormatInt(apiResponse.Data.ID, 10),
		No:         apiResponse.Data.No,
		Status:     statusText,
		TotalPrice: fmt.Sprintf("%.2f元", float64(apiResponse.Data.TotalPrice)/100.0),
		PayPrice:   fmt.Sprintf("%.2f元", float64(apiResponse.Data.PayPrice)/100.0),
		CreateTime: createTimeStr,
		Receiver:   apiResponse.Data.ReceiverName,
		Address:    fmt.Sprintf("%s (%s)", apiResponse.Data.ReceiverDetailAddress, apiResponse.Data.ReceiverMobile),
		ItemsDesc:  itemsDescBuilder.String(),
	}

	return orderDetails, nil
}

func (c *client) QueryGoods(ctx context.Context, goodsID int64) (*common.GoodsResponse, error) {
	var apiResponse common.MallResponse[common.MallProductSpu]
	queryParams := map[string]string{"id": strconv.FormatInt(goodsID, 10)}

	// 调用商城商品详情API
	if err := c.doGetRequest(ctx, "/app-api/product/spu/get-detail", queryParams, &apiResponse); err != nil {
		return nil, err
	}

	if apiResponse.Code != 0 {
		return nil, fmt.Errorf("[业务错误]%s", apiResponse.Msg)
	}

	if apiResponse.Data.ID == 0 {
		return nil, redis.ErrNil
	}

	// 状态转译
	statusText, ok := enum.ProductStatusMap[enum.ProductStatus(apiResponse.Data.Status)]
	if !ok {
		statusText = "未知状态"
	}

	goodsDetails := &common.GoodsResponse{
		ID:         apiResponse.Data.ID,
		Name:       apiResponse.Data.Name,
		Status:     statusText,
		Price:      float64(apiResponse.Data.Price) / 100.0, // 分转换为元
		Stock:      apiResponse.Data.Stock,
		SalesCount: apiResponse.Data.SalesCount,
		Desc:       apiResponse.Data.Introduction,
		Tags:       apiResponse.Data.ProductTagNameList,
		PicURL:     apiResponse.Data.PicURL,
	}

	// 生成款式摘要
	if len(apiResponse.Data.Skus) > 0 {
		var skuSummaryBuilder strings.Builder
		for _, sku := range apiResponse.Data.Skus {
			var propertiesBuilder strings.Builder
			for i, prop := range sku.Properties {
				if i > 0 {
					propertiesBuilder.WriteString(", ")
				}
				propertiesBuilder.WriteString(fmt.Sprintf("%s: %s", prop.PropertyName, prop.ValueName))
			}
			skuSummaryBuilder.WriteString(fmt.Sprintf("\n- %s; 价格: %.2f; 库存: %d", propertiesBuilder.String(), float64(sku.Price)/100.0, sku.Stock))
		}
		goodsDetails.SkuSummary = skuSummaryBuilder.String()
	}

	return goodsDetails, nil
}

func (c *client) QueryUser(ctx context.Context, userID int64) (*common.UserResponse, error) {
	var apiResponse common.MallResponse[common.MallUser]
	queryParams := map[string]string{"user_id": strconv.FormatInt(userID, 10)}

	// 调用商城用户详情API
	if err := c.doGetRequest(ctx, "/app-api/member/user/get", queryParams, &apiResponse); err != nil {
		return nil, err
	}

	if apiResponse.Code != 0 {
		return nil, fmt.Errorf("[业务错误]%s", apiResponse.Msg)
	}

	if apiResponse.Data.ID == 0 {
		return nil, redis.ErrNil
	}

	var sexStr string
	switch apiResponse.Data.Sex {
	case 1:
		sexStr = "男"
	case 2:
		sexStr = "女"
	default:
		sexStr = "未知"
	}

	userDetails := &common.UserResponse{
		ID:       strconv.FormatInt(apiResponse.Data.ID, 10),
		Nickname: apiResponse.Data.Nickname,
		Mobile:   apiResponse.Data.Mobile,
		Level:    apiResponse.Data.Level.Name,
		Point:    apiResponse.Data.Point,
		Sex:      sexStr,
	}

	return userDetails, nil
}
