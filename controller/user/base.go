package user

import (
	"net/http"

	"gitee.com/taoJie_1/mall-mcp/service"
	"github.com/gin-gonic/gin"
)

type BaseApi struct{}

func (d *BaseApi) GetOpenAPI(ctx *gin.Context) {
	spec := service.Service.UserServiceGroup.OpenAPIService.GetOpenAPISpec()
	ctx.JSON(http.StatusOK, spec)
}

func (d *BaseApi) GetGemini(ctx *gin.Context) {
	tools := service.Service.UserServiceGroup.OpenAPIService.GetGeminiTools()
	ctx.JSON(http.StatusOK, tools)
}
