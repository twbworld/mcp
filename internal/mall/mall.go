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

	"gitee.com/taoJie_1/mall-mcp/internal/redis" // 引入redis包，用于ErrNil
	"gitee.com/taoJie_1/mall-mcp/model/common"
	"gitee.com/taoJie_1/mall-mcp/model/config"
	"gitee.com/taoJie_1/mall-mcp/model/enum"
)

type Client interface {
	// QueryOrder 从商城API查询订单详情
	QueryOrder(ctx context.Context, orderID string) (*common.OrderResponse, error)
	// QueryGoods 从商城API查询商品详情
	QueryGoods(ctx context.Context, goodID int64) (*common.GoodsResponse, error)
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
	// httpReq.Header.Set("Authorization", "Bearer "+c.auth)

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
	// httpReq.Header.Set("Authorization", "Bearer "+c.auth) // 如果GET请求需要认证，可以在此设置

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

func (c *client) QueryOrder(ctx context.Context, orderID string) (*common.OrderResponse, error) {
	var apiResponse common.MallOrderGetAPIResponse
	queryParams := map[string]string{"id": orderID}
	//后期需要补充user_id参数!!!!!!!!!!!!!!!!!!

	// 调用商城订单详情API
	if err := c.doGetRequest(ctx, "/app-api/pay/order/get", queryParams, &apiResponse); err != nil {
		return nil, err
	}

	if apiResponse.Code != 0 {
		return nil, fmt.Errorf("商城API返回业务错误: %s", apiResponse.Msg)
	}

	if apiResponse.Data.ID == 0 {
		return nil, redis.ErrNil
	}

	// 状态转译
	statusText, ok := enum.OrderStatusMap[enum.OrderStatus(apiResponse.Data.Status)]
	if !ok {
		statusText = "未知状态"
	}

	orderDetails := &common.OrderResponse{
		OrderID:         strconv.FormatInt(apiResponse.Data.ID, 10),
		Status:          statusText,
		Subject:         apiResponse.Data.Subject,
		Price:           float64(apiResponse.Data.Price) / 100.0, // 分转换为元
		MerchantOrderID: apiResponse.Data.MerchantOrderID,
		ChannelCode:     apiResponse.Data.ChannelCode,
		CreateTime:      apiResponse.Data.CreateTime,
		SuccessTime:     apiResponse.Data.SuccessTime,
		RefundPrice:     float64(apiResponse.Data.RefundPrice) / 100.0, // 分转换为元
		Body:            apiResponse.Data.Body,
	}

	return orderDetails, nil
}

func (c *client) QueryGoods(ctx context.Context, goodID int64) (*common.GoodsResponse, error) {
	var apiResponse common.MallProductSpuDetailAPIResponse
	queryParams := map[string]string{"id": strconv.FormatInt(goodID, 10)}

	// 调用商城商品详情API
	if err := c.doGetRequest(ctx, "/app-api/product/spu/get-detail", queryParams, &apiResponse); err != nil {
		return nil, err
	}

	if apiResponse.Code != 0 {
		return nil, fmt.Errorf("商城API返回业务错误: %s", apiResponse.Msg)
	}

	if apiResponse.Data.ID == 0 {
		return nil, redis.ErrNil
	}

	// 状态转译
	statusText, ok := enum.ProductStatusMap[enum.ProductStatus(apiResponse.Data.Status)]
	if !ok {
		statusText = "未知状态"
	}

	goodDetails := &common.GoodsResponse{
		ID:         apiResponse.Data.ID,
		Name:       apiResponse.Data.Name,
		Status:     statusText,
		Price:      float64(apiResponse.Data.Price) / 100.0, // 分转换为元
		Stock:      apiResponse.Data.Stock,
		SalesCount: apiResponse.Data.SalesCount,
		Desc:       apiResponse.Data.Introduction, // 使用introduction而不是Description作为描述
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
		goodDetails.SkuSummary = skuSummaryBuilder.String()
	}

	return goodDetails, nil
}
