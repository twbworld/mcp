package router

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"gitee.com/taoJie_1/mall-mcp/global"
	"gitee.com/taoJie_1/mall-mcp/middleware"
	"gitee.com/taoJie_1/mall-mcp/model/common"
	"github.com/gin-gonic/gin"
	"github.com/modelcontextprotocol/go-sdk/auth"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func Start(ginServer *gin.Engine, mcpServer *mcp.Server) {
	// 限制form内存(默认32MiB)
	ginServer.MaxMultipartMemory = 32 << 20

	ginServer.Use(middleware.CorsHandle(), middleware.OptionsMethod) //全局中间件

	ginServer.StaticFile("/favicon.ico", global.Config.StaticDir+"/favicon.ico")
	ginServer.StaticFile("/robots.txt", global.Config.StaticDir+"/robots.txt")
	ginServer.LoadHTMLGlob(global.Config.StaticDir + "/*.html")
	ginServer.StaticFS("/static", http.Dir(global.Config.StaticDir))

	// 根据配置决定是否启用流式响应
	streamableOptions := &mcp.StreamableHTTPOptions{}
	if !global.Config.Mcp.Stream.Enabled {
		streamableOptions.JSONResponse = true
		global.Log.Info("MCP流式响应已禁用，将使用传统的JSON响应模式。")
	} else {
		global.Log.Info("MCP流式响应已启用。")
	}

	// 使用 NewStreamableHTTPHandler 创建一个标准的 http.Handler 来处理 MCP 请求。
	var mcpHandler http.Handler = mcp.NewStreamableHTTPHandler(func(r *http.Request) *mcp.Server {
		return mcpServer
	}, streamableOptions)

	if global.Config.Mcp.Auth != "" {
		global.Log.Debugln("MCP 服务已启用 Bearer Token 认证保护")

		// 定义 Token 验证器
		verifier := func(ctx context.Context, token string, req *http.Request) (*auth.TokenInfo, error) {
			// 简单的静态 Token 比对
			if token == global.Config.Mcp.Auth {
				return &auth.TokenInfo{
					Scopes: []string{"mcp:tools", "mcp:resources", "mcp:prompts"},
					// 这里设置为 10 年后，模拟长期有效的 API Key
					Expiration: time.Now().Add(87600 * time.Hour),
					// Subject 字段不存在，放入 Extra 中
					Extra: map[string]any{
						"sub": "agent",
					},
				}, nil
			}
			return nil, auth.ErrInvalidToken
		}

		authMiddleware := auth.RequireBearerToken(verifier, &auth.RequireBearerTokenOptions{
			// 这里可以配置 ResourceMetadataURL，用于返回 WWW-Authenticate 头
		})

		// 将原始 handler 传入中间件函数，得到新的带认证的 handler
		mcpHandler = authMiddleware(mcpHandler)

	} else {
		global.Log.Warn("MCP 服务未配置 Auth Token，当前处于公开访问模式！")
	}
	// -----------------------

	// 将 http.Handler 包装成 gin.HandlerFunc
	ginHandler := gin.WrapH(mcpHandler)

	// 用于Agent的健康检查。
	ginServer.GET("/", func(ctx *gin.Context) {
		// 如果是MCP的SSE请求，则交由MCP处理器处理
		if ctx.GetHeader("Accept") == "text/event-stream" {
			ginHandler(ctx)
			return
		}
		ctx.JSON(http.StatusOK, gin.H{
			"message": fmt.Sprintf("Welcome to the %s MCP service!", global.Config.ProjectName),
			"version": global.Version,
		})
	})

	// 完整支持 Streamable HTTP 规范，该规范要求在同一端点上处理 POST, GET, 和 DELETE
	ginServer.POST("/", ginHandler)
	ginServer.DELETE("/", ginHandler)

	// 错误处理路由
	errorRoutes := []string{"404.html", "40x.html", "50x.html"}
	for _, route := range errorRoutes {
		ginServer.GET(route, func(ctx *gin.Context) {
			ctx.HTML(http.StatusOK, "404.html", gin.H{"status": route[:3]})
		})
		ginServer.POST(route, func(ctx *gin.Context) {
			common.FailNotFound(ctx)
		})
	}

	ginServer.NoRoute(func(ctx *gin.Context) {
		if strings.Contains(ctx.Request.Header.Get("Accept"), "text/html") {
			ctx.HTML(http.StatusNotFound, "404.html", gin.H{"status": "404"})
		} else {
			common.FailNotFound(ctx)
		}
	})
}
