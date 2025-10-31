package user

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"gitee.com/taoJie_1/mall-mcp/global"
	"gitee.com/taoJie_1/mall-mcp/model/common"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// QueryOrderTool 是 `query_order` 工具的具体实现。
// 它符合 `mcp.AddTool` 所需的函数签名，并通过 MCP 进度通知机制实现流式响应。
func QueryOrderTool(ctx context.Context, req *mcp.CallToolRequest, input common.QueryOrderInput) (*mcp.CallToolResult, *common.QueryOrderOutput, error) {
	// 通过 req.Session 获取当前服务器会话，用于发送通知。
	session := req.Session

	// 从工具调用参数的元数据中获取 progressToken。
	// 这是客户端期望接收流式更新的凭证。
	progressToken := req.Params.GetProgressToken()
	if progressToken == nil {
		// 如果客户端没有请求进度通知，则此工具无法正常工作，返回错误。
		return nil, nil, fmt.Errorf("客户端必须在工具调用中提供 'progressToken' 以接收流式响应")
	}

	var progressCounter float64
	// 定义一个辅助函数，用于发送进度通知。
	sendProgress := func(step string, message string, data interface{}) {
		payload := common.OrderProgressData{
			Step:    step,
			Message: message,
			Data:    data,
		}
		// 将业务数据结构JSON序列化后放入通知的 Message 字段。
		jsonData, err := json.Marshal(payload)
		if err != nil {
			global.Log.Errorf("序列化进度数据失败: %v", err)
			return
		}

		progressParams := &mcp.ProgressNotificationParams{
			ProgressToken: progressToken,
			Message:       string(jsonData),
			Progress:      progressCounter,
		}
		if err := session.NotifyProgress(ctx, progressParams); err != nil {
			global.Log.Warnf("发送 MCP 进度通知失败: %v", err)
		}
		progressCounter++
	}

	// --- 开始执行业务逻辑 ---

	// 1. 发送“开始”通知
	sendProgress("start", "已接收请求，正在查询订单信息...", nil)

	// 2. 调用商城API获取订单基本信息
	httpClient := &http.Client{Timeout: time.Duration(global.Config.Mall.Timeout) * time.Second}
	reqBody, err := json.Marshal(map[string]string{"order_id": input.OrderID})
	if err != nil {
		sendProgress("error", "创建请求体失败", nil)
		return nil, nil, fmt.Errorf("创建请求体失败: %w", err)
	}

	mallURL := fmt.Sprintf("%s/api/v1/orders/query", global.Config.Mall.Url)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, mallURL, bytes.NewBuffer(reqBody))
	if err != nil {
		sendProgress("error", "创建HTTP请求失败", nil)
		return nil, nil, fmt.Errorf("创建HTTP请求失败: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+global.Config.Mall.Auth)

	resp, err := httpClient.Do(httpReq)
	if err != nil {
		sendProgress("error", "调用商城API失败", nil)
		return nil, nil, fmt.Errorf("调用商城API失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		errMsg := fmt.Sprintf("商城API返回错误状态: %d, 响应: %s", resp.StatusCode, string(bodyBytes))
		sendProgress("error", errMsg, nil)
		return nil, nil, fmt.Errorf(errMsg)
	}

	var orderDetails common.MallOrderResponse
	if err := json.NewDecoder(resp.Body).Decode(&orderDetails); err != nil {
		sendProgress("error", "解析商城API响应失败", nil)
		return nil, nil, fmt.Errorf("解析商城API响应失败: %w", err)
	}

	// 3. 发送包含订单信息的通知
	sendProgress("order_info", "", orderDetails)

	// 4. 模拟其他耗时操作后，发送“完成”通知
	time.Sleep(200 * time.Millisecond)
	sendProgress("finish", "订单详情查询完成", nil)

	// 5. 返回最终的、结构化的工具调用结果。
	finalOutput := &common.QueryOrderOutput{
		Status:  "success",
		Message: "订单详情已通过流式通知发送。",
	}
	return nil, finalOutput, nil
}
