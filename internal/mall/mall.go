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

func (c *client) QueryOrder(ctx context.Context, orderID string) (*common.MallOrderResponse, error) {
	reqBody, err := json.Marshal(map[string]string{"order_id": orderID})
	if err != nil {
		return nil, fmt.Errorf("创建请求体失败: %w", err)
	}

	mallURL := fmt.Sprintf("%s/api/v1/orders/query", c.url)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, mallURL, bytes.NewBuffer(reqBody))
	if err != nil {
		return nil, fmt.Errorf("创建HTTP请求失败: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	// httpReq.Header.Set("Authorization", "Bearer "+c.auth)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("调用商城API失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("商城API返回错误状态: %d, 响应: %s", resp.StatusCode, string(bodyBytes))
	}

	var orderDetails common.MallOrderResponse
	if err := json.NewDecoder(resp.Body).Decode(&orderDetails); err != nil {
		return nil, fmt.Errorf("解析商城API响应失败: %w", err)
	}
	return &orderDetails, nil
}
