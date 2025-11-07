package common

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"sort"
	"strconv"
	"time"

	"gitee.com/taoJie_1/mall-mcp/global"
	"gitee.com/taoJie_1/mall-mcp/internal/redis"
	"gitee.com/taoJie_1/mall-mcp/utils"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type McpService struct{}

// FetchWithCache 是一个通用的缓存回源泛型函数
// T 是期望从缓存或回源函数中获取的数据结构类型
// dest: 用于接收解码后数据的指针
// key: redis缓存的key
// ttlInSeconds: 缓存过期时间（秒），如果<=0，则使用配置的默认值
// fetcher: 当缓存未命中时，执行此函数来获取源数据
func FetchWithCache[T any](ctx context.Context, redisClient redis.Service, dest *T, key string, ttlInSeconds int64, fetcher func() (any, error)) error {
	if global.Config.Debug {
		global.Log.Debugf("Debug模式下不使用缓存, 直接回源: %s", key)
		rawData, fetchErr := fetcher()
		if fetchErr != nil {
			return fetchErr
		}
		data, jsonErr := json.Marshal(rawData)
		if jsonErr != nil {
			global.Log.Errorf("序列化详情失败: %v", jsonErr)
			return jsonErr
		}
		return json.Unmarshal(data, dest)
	}

	// 1. 检查缓存
	cachedData, err := redisClient.Get(ctx, key).Result()
	if err == nil { // 缓存命中
		if cachedData == redis.CachePlaceholder {
			return redis.ErrNil
		}
		if err := json.Unmarshal([]byte(cachedData), dest); err == nil {
			return nil
		}
		global.Log.Warnf("缓存数据损坏, key: %s, data: %s", key, cachedData)
	} else if err != redis.ErrNil {
		global.Log.Errorf("查询缓存失败: %v", err)
	}

	// 2. 缓存未命中，尝试获取分布式锁
	lockKey := "lock:" + key
	lockAcquired, err := redisClient.SetNX(ctx, lockKey, "1", time.Duration(global.Config.Redis.LockExpiry)*time.Second).Result()
	if err != nil {
		global.Log.Errorf("获取查询锁失败: %v", err)
	}

	if !lockAcquired {
		// 未获取到锁，稍等后重试（从缓存中）
		time.Sleep(100 * time.Millisecond)
		return FetchWithCache(ctx, redisClient, dest, key, ttlInSeconds, fetcher)
	}
	defer redisClient.Del(ctx, lockKey)

	// 3. 获取到锁，执行回源函数
	rawData, fetchErr := fetcher()

	// 4. 处理回源结果并更新缓存
	if fetchErr != nil {
		// 回源失败，缓存一个空占位符，防止缓存穿透
		ttl := utils.GetTTLWithJitter(5) // 对空值设置较短的过期时间
		if err := redisClient.Set(ctx, key, redis.CachePlaceholder, ttl).Err(); err != nil {
			global.Log.Errorf("设置空缓存失败: %v", err)
		}
		return fetchErr
	}

	data, jsonErr := json.Marshal(rawData)
	if jsonErr != nil {
		global.Log.Errorf("序列化详情失败: %v", jsonErr)
		return jsonErr
	}

	if ttlInSeconds <= 0 {
		ttlInSeconds = global.Config.Redis.CacheDefaultExpiry
	}
	ttl := utils.GetTTLWithJitter(ttlInSeconds)
	if err := redisClient.Set(ctx, key, data, ttl).Err(); err != nil {
		global.Log.Errorf("设置缓存失败: %v", err)
	}

	return json.Unmarshal(data, dest)
}

// BuildAndStreamMcpSuccessResponse 根据详情构建并流式传输MCP成功调用结果。
func BuildAndStreamMcpSuccessResponse[T any](ctx context.Context, req *mcp.CallToolRequest, entityName, entityID string, details T) (*mcp.CallToolResult, any, error) {
	// 如果禁用了流式响应，则回退到旧的单次响应模式
	if !global.Config.Mcp.Stream.Enabled {
		return buildLegacyMcpSuccessResponse(req, entityName, entityID, details)
	}

	var traceID any
	var progressToken any

	if req != nil && req.Params != nil {
		progressToken = req.Params.GetProgressToken()
		if req.Params.Meta != nil {
			traceID = req.Params.Meta["trace_id"]
		}
	}

	contentParts, hasPriorityTags := buildContentFromStruct(details)

	// 如果没有优先级标签或客户端不支持进度通知(req/Session为nil也意味着不支持), 则使用传统方式
	if !hasPriorityTags || progressToken == nil || req == nil || req.Session == nil {
		return buildLegacyMcpSuccessResponse(req, entityName, entityID, details)
	}

	// 流式发送进度通知
	go func() {
		for i, part := range contentParts {
			time.Sleep(time.Duration(global.Config.Mcp.Stream.DelayMs) * time.Millisecond)
			progress := float64(i+1)
			total := float64(len(contentParts))
			textContent, ok := part.(*mcp.TextContent)
			if !ok {
				continue
			}

			// 使用 req.Session.NotifyProgress 发送进度更新
			// 注意：这里的上下文使用的是父级上下文，如果需要更精细的控制，可以创建新的上下文
			if err := req.Session.NotifyProgress(ctx, &mcp.ProgressNotificationParams{
				ProgressToken: progressToken,
				Progress:      progress,
				Total:         total,
				Message:       textContent.Text,
			}); err != nil {
				global.Log.Warnf("发送MCP进度通知失败: %v", err)
				// 在生产环境中，您可能需要更复杂的错误处理逻辑
				return
			}
		}
	}()

	// 流式响应的最终结果可以是一个摘要或确认信息
	finalContent := &mcp.TextContent{
		Text: fmt.Sprintf("已开始流式传输 %s %s 的详细信息。", entityName, entityID),
		Annotations: &mcp.Annotations{
			Priority: 1.0, // 最终确认信息优先级最高
		},
	}

	result := &mcp.CallToolResult{
		Meta: mcp.Meta{
			"trace_id": traceID,
		},
		StructuredContent: details, // 结构化数据仍然完整返回，供客户端UI使用
		Content:           []mcp.Content{finalContent},
	}

	return result, nil, nil
}

// buildLegacyMcpSuccessResponse 是原始的、不区分优先级的响应构建逻辑
func buildLegacyMcpSuccessResponse[T any](req *mcp.CallToolRequest, entityName, entityID string, details T) (*mcp.CallToolResult, any, error) {
	detailsJSON, err := json.MarshalIndent(details, "", "  ")
	var contentText string
	if err != nil {
		// 如果JSON序列化失败，回退到使用 Go 的默认格式
		contentText = fmt.Sprintf("%s %s 详情: %+v", entityName, entityID, details)
		global.Log.Errorf("序列化%s详情为JSON失败, 将回退到普通格式: %v; 数据:%s", entityName, err, contentText)
	} else {
		contentText = fmt.Sprintf("%s %s 详情:\n```json\n%s\n```", entityName, entityID, string(detailsJSON))
	}

	// 从请求的 Meta 中提取 trace_id 并传递到响应的 Meta 中
	var traceID any
	if req != nil && req.Params != nil && req.Params.Meta != nil {
		traceID = req.Params.Meta["trace_id"]
	}

	result := &mcp.CallToolResult{
		Meta: mcp.Meta{
			"trace_id": traceID,
		},
		// StructuredContent 字段允许客户端（如前端UI）以结构化方式消费数据
		StructuredContent: details,
		// Content 字段为 LLM 提供易于理解的文本格式
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: contentText,
				Annotations: &mcp.Annotations{
					// 为每一段内容标记其相对重要性，从而允许客户端(Agent)进行差异化、有主次的展示
					Priority: 1.0,
				},
			},
		},
	}

	return result, nil, nil
}

// buildContentFromStruct 使用反射解析结构体标签来创建 mcp.Content 切片
func buildContentFromStruct(data interface{}) ([]mcp.Content, bool) {
	val := reflect.ValueOf(data)
	// 如果是指针，获取其指向的元素
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}
	// 必须是结构体
	if val.Kind() != reflect.Struct {
		return nil, false
	}

	typ := val.Type()
	parts := make([]mcp.Content, 0, val.NumField())
	hasTags := false

	for i := 0; i < val.NumField(); i++ {
		field := typ.Field(i)
		priorityStr := field.Tag.Get("mcp_priority")
		name := field.Tag.Get("mcp_name")

		if priorityStr == "" || name == "" {
			continue
		}
		hasTags = true

		priority, err := strconv.ParseFloat(priorityStr, 64)
		if err != nil {
			// 如果优先级标签格式不正确，则跳过
			global.Log.Warnf("解析mcp_priority标签失败 '%s': %v", priorityStr, err)
			continue
		}

		fieldValue := val.Field(i)
		var valueStr string
		// 根据字段类型格式化其值
		switch fieldValue.Kind() {
		case reflect.String:
			valueStr = fieldValue.String()
		case reflect.Float32, reflect.Float64:
			valueStr = fmt.Sprintf("%.2f", fieldValue.Float())
		default:
			valueStr = fmt.Sprintf("%v", fieldValue.Interface())
		}

		parts = append(parts, &mcp.TextContent{
			Text: fmt.Sprintf("%s: %s", name, valueStr),
			Annotations: &mcp.Annotations{
				Priority: priority,
			},
		})
	}

	// 按优先级从高到低排序
	sort.Slice(parts, func(i, j int) bool {
		return parts[i].(*mcp.TextContent).Annotations.Priority > parts[j].(*mcp.TextContent).Annotations.Priority
	})

	return parts, hasTags
}

// BuildMcpErrorResponse 构建一个对LLM友好的业务级错误响应
func BuildMcpErrorResponse(entityName string, err error) (*mcp.CallToolResult, any, error) {
	// 为最终用户和AI助手提供不同粒度的错误信息
	userContent := &mcp.TextContent{
		Text: fmt.Sprintf("抱歉，查询%s失败，系统遇到了一些问题，请稍后再试。", entityName),
		Annotations: &mcp.Annotations{
			Audience: []mcp.Role{"user"},
		},
	}

	assistantContent := &mcp.TextContent{
		Text: fmt.Sprintf("查询%s的下游服务失败: %v。请检查下游服务健康状况或分析错误信息以决定下一步操作。", entityName, err),
		Annotations: &mcp.Annotations{
			Audience: []mcp.Role{"assistant"},
		},
	}

	result := &mcp.CallToolResult{
		IsError: true, // 明确告知这是一个业务错误
		Content: []mcp.Content{userContent, assistantContent},
	}

	// 错误已被封装到MCP响应中，因此第三个返回值为nil，防止go-sdk框架再次包装成协议错误
	return result, nil, nil
}
