package common

// OpenAPI 定义了 OpenAPI 3.0 规范的根结构。
type OpenAPI struct {
	OpenAPI    string                     `json:"openapi"`
	Info       OpenAPIInfo                `json:"info"`
	Servers    []OpenAPIServer            `json:"servers"`
	Paths      map[string]OpenAPIPathItem `json:"paths"`
	Components OpenAPIComponents          `json:"components"`
}

// OpenAPIInfo 提供有关 API 的元数据。
type OpenAPIInfo struct {
	Title   string `json:"title"`
	Version string `json:"version"`
}

// OpenAPIServer 提供到目标服务器的连接信息。
type OpenAPIServer struct {
	URL string `json:"url"`
}

// OpenAPIPathItem 描述了单个路径上可用的操作。
type OpenAPIPathItem struct {
	Post *OpenAPIOperation `json:"post,omitempty"`
	Get  *OpenAPIOperation `json:"get,omitempty"`
}

// OpenAPIOperation 定义了路径上的单个 API 操作。
type OpenAPIOperation struct {
	Tags        []string                   `json:"tags,omitempty"`
	Summary     string                     `json:"summary"`
	Description string                     `json:"description"`
	OperationID string                     `json:"operationId"`
	RequestBody *OpenAPIRequestBody        `json:"requestBody,omitempty"`
	Responses   map[string]OpenAPIResponse `json:"responses"`
}

// OpenAPIRequestBody 描述了单个请求体。
type OpenAPIRequestBody struct {
	Description string                      `json:"description"`
	Required    bool                        `json:"required"`
	Content     map[string]OpenAPIMediaType `json:"content"`
}

// OpenAPIMediaType 提供媒体类型的 schema 和示例。
type OpenAPIMediaType struct {
	Schema *OpenAPISchema `json:"schema"`
}

// OpenAPISchema 定义了数据类型的 schema。
type OpenAPISchema struct {
	Ref        string                     `json:"$ref,omitempty"`
	Type       string                     `json:"type,omitempty"`
	Properties map[string]OpenAPIProperty `json:"properties,omitempty"`
	Required   []string                   `json:"required,omitempty"`
}

// OpenAPIProperty 定义了 schema 中的单个属性。
type OpenAPIProperty struct {
	Type        string      `json:"type"`
	Description string      `json:"description"`
	Example     interface{} `json:"example,omitempty"`
}

// OpenAPIResponse 描述了 API 操作的单个响应。
type OpenAPIResponse struct {
	Description string                      `json:"description"`
	Content     map[string]OpenAPIMediaType `json:"content,omitempty"`
}

// OpenAPIComponents 包含一组可在OAS规范不同位置重用的对象。
type OpenAPIComponents struct {
	Schemas map[string]OpenAPISchema `json:"schemas"`
}


// GeminiTools 定义了 Gemini function calling 的JSON结构。
type GeminiTools struct {
	Tool GeminiTool `json:"tool"`
}

type GeminiTool struct {
	FunctionDeclarations []GeminiFunctionDeclaration `json:"function_declarations"`
}

// GeminiFunctionDeclaration 描述了供 Gemini 模型调用的单个工具。
type GeminiFunctionDeclaration struct {
	Name        string           `json:"name"`
	Description string           `json:"description"`
	Parameters  *GeminiParameter `json:"parameters,omitempty"`
}

// GeminiParameter 定义了函数的参数，类似于 JSON Schema。
type GeminiParameter struct {
	Type       string                    `json:"type"`
	Properties map[string]GeminiProperty `json:"properties,omitempty"`
	Required   []string                  `json:"required,omitempty"`
}

// GeminiProperty 定义了参数中的单个属性。
type GeminiProperty struct {
	Type        string `json:"type"`
	Description string `json:"description"`
}
