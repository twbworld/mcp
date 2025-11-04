package common

import (
	"net/http"

	"gitee.com/taoJie_1/mall-mcp/model/enum"
	"github.com/gin-gonic/gin"
)

type Response struct {
	Code  enum.ResCode `json:"code"`
	Data  interface{}  `json:"data"`
	Msg   enum.Msg     `json:"msg"`
	Token string       `json:"token,omitempty"`
}

func result(ctx *gin.Context, code enum.ResCode, msg enum.Msg, data interface{}) {
	ctx.JSON(http.StatusOK, Response{
		Code: code,
		Data: data,
		Msg:  msg,
	})
}

func resultWs(c chan *Response, code enum.ResCode, msg enum.Msg, data interface{}) {
	c <- &Response{
		Code: code,
		Data: data,
		Msg:  msg,
	}
}

// 带data
func Success(ctx *gin.Context, data interface{}) {
	result(ctx, enum.SuccessCode, enum.DefaultSuccessMsg, data)
}

func SuccessWs(c chan *Response, data interface{}) {
	resultWs(c, enum.SuccessCode, enum.DefaultSuccessMsg, data)
}

// 带msg,不带data
func SuccessOk(ctx *gin.Context, message string) {
	result(ctx, enum.SuccessCode, enum.Msg(message), map[string]interface{}{})
}

func SuccessAuth(ctx *gin.Context, token string, data interface{}) {
	ctx.JSON(http.StatusOK, Response{
		Code:  enum.SuccessCode,
		Data:  data,
		Msg:   enum.DefaultSuccessMsg,
		Token: token,
	})
}

func SuccessAuthWs(c chan *Response, token string) {
	c <- &Response{
		Code:  enum.SuccessCode,
		Data:  make(map[string]interface{}, 0),
		Msg:   enum.DefaultSuccessMsg,
		Token: token,
	}
}

func Fail(ctx *gin.Context, message string) {
	result(ctx, enum.ErrorCode, enum.Msg(message), map[string]interface{}{})
}

func FailWs(c chan *Response, message string) {
	resultWs(c, enum.ErrorCode, enum.Msg(message), map[string]interface{}{})
}

func FailNotFound(ctx *gin.Context) {
	ctx.JSON(http.StatusNotFound, Response{
		Code: enum.ErrorCode,
		Msg:  enum.DefaultFailMsg,
	})
}

// token过期
func FailAuth(ctx *gin.Context, message string) {
	ctx.AbortWithStatusJSON(http.StatusOK, Response{
		Code: enum.AuthErrorCode,
		Msg:  enum.Msg(message),
		Data: make(map[string]interface{}, 0),
	})
}

// token过期
func FailAuthWs(c chan *Response, message string) {
	resultWs(c, enum.AuthErrorCode, enum.Msg(message), map[string]interface{}{})
}

// MallOrderResponse 模拟商城API的订单响应结构
// `mcp_name` 和 `mcp_priority` 标签用于 MCP 响应中的内容优先级排序
type MallOrderResponse struct {
	Title           string  `json:"title" mcp_name:"订单名称" mcp_priority:"0.9"`
	Desc            string  `json:"desc" mcp_name:"订单描述" mcp_priority:"0.5"`
	OrderPrice      float64 `json:"order_price" mcp_name:"订单金额" mcp_priority:"0.8"`
	ShippingAddress string  `json:"shipping_address" mcp_name:"配送地址" mcp_priority:"0.7"`
	OrderStatus     string  `json:"order_status" mcp_name:"订单状态" mcp_priority:"1.0"`
}

type MallGoodResponse struct {
	Title string  `json:"title" mcp_name:"商品名称" mcp_priority:"1.0"`
	Price float64 `json:"price" mcp_name:"商品价格" mcp_priority:"0.9"`
	Desc  string  `json:"desc" mcp_name:"商品描述" mcp_priority:"0.7"`
}
