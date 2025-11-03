package router

import (
	"fmt"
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

	// 使用 NewStreamableHTTPHandler 创建一个标准的 http.Handler 来处理 MCP 请求。
	// 配置 JSONResponse: true 以强制使用传统 HTTP 响应模式，而非流式 SSE。
	handler := mcp.NewStreamableHTTPHandler(func(r *http.Request) *mcp.Server {
		return mcpServer // 对于所有请求，都返回同一个 mcpServer 实例
	}, &mcp.StreamableHTTPOptions{JSONResponse: true})

	// 用于Agent的健康检查。
	ginServer.GET("/", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{
			"message": fmt.Sprintf("Welcome to the %s MCP service!", global.Config.ProjectName),
			"version": global.Version,
		})
	})
	// 返回Mcp能力说明
	ginServer.POST("/", gin.WrapH(handler))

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
