package router

import (
	"net/http"
	"strings"

	"gitee.com/taoJie_1/mall-mcp/global"
	"gitee.com/taoJie_1/mall-mcp/middleware"
	"gitee.com/taoJie_1/mall-mcp/model/common"
	"github.com/gin-gonic/gin"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	// "github.com/modelcontextprotocol/go-sdk/oauthex"
)

func Start(ginServer *gin.Engine, mcpServer *mcp.Server) {
	// 限制form内存(默认32MiB)
	ginServer.MaxMultipartMemory = 32 << 20

	ginServer.Use(middleware.CorsHandle(), middleware.OptionsMethod) //全局中间件

	ginServer.StaticFile("/favicon.ico", global.Config.StaticDir+"/favicon.ico")
	ginServer.StaticFile("/robots.txt", global.Config.StaticDir+"/robots.txt")
	ginServer.LoadHTMLGlob(global.Config.StaticDir + "/*.html")
	ginServer.StaticFS("/static", http.Dir(global.Config.StaticDir))

	// 根路由，提供基本的服务信息。
	ginServer.GET("/", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{
			"message": "Welcome to the MCP service!",
			"version": global.Version,
		})
	})

	// 为 MCP 能力发现添加标准端点。
	// 这允许客户端（如 gemini-cli）通过标准的 GET 请求来发现此服务器提供的工具。
	// ginServer.GET("/openapi.json", func(c *gin.Context) {
	// 	c.JSON(http.StatusOK, oauthex.NewOpenAPI(mcpServer))
	// })
	// ginServer.GET("/swagger.json", func(c *gin.Context) {
	// 	c.JSON(http.StatusOK, oauthex.NewOpenAPI(mcpServer))
	// })
	// ginServer.GET("/gemini-tools.json", func(c *gin.Context) {
	// 	c.JSON(http.StatusOK, oauthex.NewGeminiTools(mcpServer))
	// })

	// 统一的 MCP 端点，用于处理核心的 JSON-RPC 消息。
	// 使用 NewStreamableHTTPHandler 创建一个标准的 http.Handler 来处理 MCP 请求。
	handler := mcp.NewStreamableHTTPHandler(func(r *http.Request) *mcp.Server {
		return mcpServer // 对于所有请求，都返回同一个 mcpServer 实例
	}, nil) // 使用默认的 StreamableHTTPOptions

	// POST 用于客户端向服务器发送请求/通知。
	ginServer.POST("/mcp", gin.WrapH(handler))
	ginServer.POST("/", gin.WrapH(handler))
	// GET 用于客户端建立 SSE 长连接，以接收来自服务器的流式消息或通知。
	ginServer.GET("/mcp", gin.WrapH(handler))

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
