package mall

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"gitee.com/taoJie_1/mall-mcp/model/common"
	"gitee.com/taoJie_1/mall-mcp/model/config"
)

type Client interface {
	// QueryOrder 从商城API查询订单详情
	QueryOrder(ctx context.Context, orderID string) (*common.MallOrderResponse, error)
	// QueryGoods 从商城API查询商品详情
	QueryGoods(ctx context.Context, goodID string) (*common.MallGoodResponse, error)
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

// doRequest 是一个通用的请求执行函数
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

func (c *client) QueryOrder(ctx context.Context, orderID string) (*common.MallOrderResponse, error) {
	var orderDetails common.MallOrderResponse
	payload := map[string]string{"order_id": orderID}
	if err := c.doRequest(ctx, "/api/v1/orders/query", payload, &orderDetails); err != nil {
		return nil, err
	}
	return &orderDetails, nil
}

func (c *client) QueryGoods(ctx context.Context, goodID string) (*common.MallGoodResponse, error) {
	var goodDetails common.MallGoodResponse
	payload := map[string]string{"good_id": goodID}
	if err := c.doRequest(ctx, "/api/v1/goods/query", payload, &goodDetails); err != nil {
		return nil, err
	}
	return &goodDetails, nil
}
