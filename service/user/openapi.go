package user

import (
	"gitee.com/taoJie_1/mall-mcp/global"
	"gitee.com/taoJie_1/mall-mcp/model/common"
	"gitee.com/taoJie_1/mall-mcp/model/enum"
	"gitee.com/taoJie_1/mall-mcp/utils"
)

// OpenAPIService 定义了生成 API 规范的接口。
type OpenAPIService interface {
	// InitSpecs 在服务启动时构建并缓存 API 规范。
	InitSpecs()
	// GetOpenAPISpec 返回缓存的 OpenAPI 规范。
	GetOpenAPISpec() *common.OpenAPI
	// GetGeminiTools 返回缓存的 Gemini Tools 规范。
	GetGeminiTools() *common.GeminiTools
}

type openapiService struct {
	openAPISpec *common.OpenAPI
	geminiTools *common.GeminiTools
}

// NewOpenAPIService 创建一个新的 OpenAPIService 实例。
func NewOpenAPIService() OpenAPIService {
	return &openapiService{}
}

// InitSpecs 构建 API 规范。
func (s *openapiService) InitSpecs() {
	// --- 定义示例工具：查询订单 ---
	queryOrderParams := map[string]common.OpenAPIProperty{
		"order_id": {
			Type:        "string",
			Description: "唯一的订单ID。",
			Example:     "20241030123456",
		},
	}
	queryOrderRequired := []string{"order_id"}

	// --- 构建 OpenAPI 规范 (唯一信源) ---
	s.openAPISpec = &common.OpenAPI{
		OpenAPI: "3.0.0",
		Info: common.OpenAPIInfo{
			Title:   global.Config.ProjectName,
			Version: global.Version,
		},
		Servers: []common.OpenAPIServer{
			{URL: global.Config.Domain},
		},
		Paths: map[string]common.OpenAPIPathItem{
			"/api/v1/orders/query": {
				Post: &common.OpenAPIOperation{
					Tags:        []string{"Order"},
					Summary:     "查询订单详情",
					Description: "根据订单号查询单个订单的详细信息。此接口采用流式响应（Newline Delimited JSON），会分块返回订单基本信息、物流信息等。",
					OperationID: "queryOrder",
					RequestBody: &common.OpenAPIRequestBody{
						Description: "订单查询请求",
						Required:    true,
						Content: map[string]common.OpenAPIMediaType{
							string(enum.ContentTypeJSON): {
								Schema: &common.OpenAPISchema{
									Type:       "object",
									Properties: queryOrderParams,
									Required:   queryOrderRequired,
								},
							},
						},
					},
					Responses: map[string]common.OpenAPIResponse{
						"200": {
							Description: "流式响应成功。响应体为 Newline Delimited JSON (NDJSON) 流，每个JSON对象占一行。",
							Content: map[string]common.OpenAPIMediaType{
								"application/x-ndjson": {
									Schema: &common.OpenAPISchema{
										Type: "object",
										Properties: map[string]common.OpenAPIProperty{
											"step": {
												Type:        "string",
												Description: "当前处理步骤的标识 (e.g., 'start', 'order_info', 'logistics_info', 'finish', 'error').",
												Example:     "order_info",
											},
											"data": {
												Type:        "object",
												Description: "该步骤返回的具体业务数据。",
												Example:     map[string]interface{}{"title": "2025款 苹果iphone17 时尚手机", "desc": "配置64G...", "order_price": 2666.00, "shipping_address": "北京市朝阳区建国路88号SOHO现代城A座1001室", "order_status": "已发货"},
											},
											"message": {
												Type:        "string",
												Description: "附加的提示信息。",
												Example:     "订单详情查询完成",
											},
										},
									},
								},
							},
						},
					},
				},
			},
		},
		Components: common.OpenAPIComponents{
			Schemas: map[string]common.OpenAPISchema{
				"DefaultSuccessResponse": {
					Type: "object",
					Properties: map[string]common.OpenAPIProperty{
						"code": {
							Type:        "integer",
							Description: "业务码, 0表示成功, 其他表示错误",
							Example:     int8(enum.SuccessCode),
						},
						"msg": {
							Type:        "string",
							Description: "提示信息",
							Example:     enum.DefaultSuccessMsg,
						},
						"data": {
							Type:        "object",
							Description: "业务数据, 具体结构视接口而定",
						},
					},
				},
			},
		},
	}

	// --- 从 OpenAPI 规范自动生成 Gemini Tools ---
	s.geminiTools = s.convertOpenAPIToGeminiTools(s.openAPISpec)
}

// convertOpenAPIToGeminiTools 将 OpenAPI 规范转换为 Gemini Tools 格式。
func (s *openapiService) convertOpenAPIToGeminiTools(spec *common.OpenAPI) *common.GeminiTools {
	var functions []common.GeminiFunctionDeclaration

	for _, pathItem := range spec.Paths {
		// 目前只考虑 POST 操作
		if pathItem.Post == nil {
			continue
		}
		op := pathItem.Post

		// 基础函数声明
		funcDecl := common.GeminiFunctionDeclaration{
			// 约定：使用 OperationID，并将其转换为蛇形命名法以供 LLM 使用。
			Name:        utils.CamelToSnake(op.OperationID),
			Description: op.Summary, // Summary 通常很适合作为 LLM 的功能描述
		}

		// 处理参数
		if op.RequestBody != nil && op.RequestBody.Content[enum.ContentTypeJSON].Schema != nil {
			schema := op.RequestBody.Content[enum.ContentTypeJSON].Schema
			if schema.Type == "object" && len(schema.Properties) > 0 {
				geminiParams := &common.GeminiParameter{
					Type:       "object",
					Properties: make(map[string]common.GeminiProperty),
					Required:   schema.Required,
				}

				for propName, propDetails := range schema.Properties {
					geminiParams.Properties[propName] = common.GeminiProperty{
						Type:        propDetails.Type,
						Description: propDetails.Description,
					}
				}
				funcDecl.Parameters = geminiParams
			}
		}
		functions = append(functions, funcDecl)
	}

	return &common.GeminiTools{
		Tool: common.GeminiTool{
			FunctionDeclarations: functions,
		},
	}
}

func (s *openapiService) GetOpenAPISpec() *common.OpenAPI {
	return s.openAPISpec
}

func (s *openapiService) GetGeminiTools() *common.GeminiTools {
	return s.geminiTools
}
