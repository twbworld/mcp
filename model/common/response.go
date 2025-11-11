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

type NotifyResponse struct {
	Name string `json:"name"`
}

// GoodsResponse 对商城响应转换后的标准结构
// `mcp_name` 和 `mcp_priority` 标签用于 MCP 响应中的内容优先级排序
type GoodsResponse struct {
	ID         int64    `json:"id" mcp_name:"id" mcp_priority:"0.7"`
	Name       string   `json:"title" mcp_name:"商品名称" mcp_priority:"1.0"`
	PicURL     string   `json:"picUrl" mcp_name:"picUrl" mcp_priority:"0.7"`
	Status     string   `json:"status" mcp_name:"商品状态" mcp_priority:"0.95"`
	Price      float64  `json:"price" mcp_name:"商品价格" mcp_priority:"0.9"`
	SkuSummary string   `json:"sku_summary" mcp_name:"款式摘要" mcp_priority:"0.85"`
	Stock      int64    `json:"stock" mcp_name:"库存" mcp_priority:"0.8"`
	SalesCount int64    `json:"sales_count" mcp_name:"销量" mcp_priority:"0.75"`
	Tags       []string `json:"tags" mcp_name:"商品标签" mcp_priority:"0.6"`
	Desc       string   `json:"desc" mcp_name:"商品描述" mcp_priority:"0.7"`
}

// SkuAPI 定义了商城原始响应中SKU的数据结构
type SkuAPI struct {
	ID         int64 `json:"id"`
	Properties []struct {
		PropertyID   int64  `json:"propertyId"`
		PropertyName string `json:"propertyName"`
		ValueID      int64  `json:"valueId"`
		ValueName    string `json:"valueName"`
	} `json:"properties"`
	Price  int64  `json:"price"`
	PicURL string `json:"picUrl"`
	Stock  int64  `json:"stock"`
}

// MallProductSpuDetailAPIResponse 模拟商城API的商品详情原始响应结构
type MallProductSpuDetailAPIResponse struct {
	Code int64 `json:"code"`
	Data struct {
		ID                 int64    `json:"id"`
		Name               string   `json:"name"`
		Introduction       string   `json:"introduction"`
		Description        string   `json:"description"`
		PicURL             string   `json:"picUrl"`
		Status             int64    `json:"status"` // 0-下架 1-上架
		Price              int64    `json:"price"`  // 单位：分
		Stock              int64    `json:"stock"`
		SalesCount         int64    `json:"salesCount"`
		ProductTagNameList []string `json:"productTagNameList"`
		Skus               []SkuAPI `json:"skus"`
	} `json:"data"`
	Msg string `json:"msg"`
}

// OrderResponse 对商城响应转换后的标准结构
type OrderResponse struct {
	OrderID         string  `json:"order_id" mcp_name:"支付订单编号" mcp_priority:"1.0"`
	Status          string  `json:"status" mcp_name:"订单状态" mcp_priority:"0.95"`
	Subject         string  `json:"subject" mcp_name:"商品标题" mcp_priority:"0.9"`
	Price           float64 `json:"price" mcp_name:"支付金额" mcp_priority:"0.85"`
	MerchantOrderID string  `json:"merchant_order_id" mcp_name:"商户订单号" mcp_priority:"0.8"`
	ChannelCode     string  `json:"channel_code" mcp_name:"支付渠道" mcp_priority:"0.7"`
	CreateTime      string  `json:"create_time" mcp_name:"创建时间" mcp_priority:"0.6"`
	SuccessTime     string  `json:"success_time" mcp_name:"支付成功时间" mcp_priority:"0.5"`
	RefundPrice     float64 `json:"refund_price" mcp_name:"退款金额" mcp_priority:"0.4"`
	Body            string  `json:"body" mcp_name:"商品描述" mcp_priority:"0.3"`
}

// MallOrderGetAPIResponse 模拟商城API的订单详情原始响应结构
type MallOrderGetAPIResponse struct {
	Code int64 `json:"code"`
	Data struct {
		ID              int64   `json:"id"`
		AppID           int64   `json:"appId"`
		ChannelID       int64   `json:"channelId"`
		ChannelCode     string  `json:"channelCode"`
		MerchantOrderID string  `json:"merchantOrderId"`
		Subject         string  `json:"subject"`
		Body            string  `json:"body"`
		NotifyURL       string  `json:"notifyUrl"`
		Price           int64   `json:"price"` // 单位：分
		ChannelFeeRate  float64 `json:"channelFeeRate"`
		ChannelFeePrice int64   `json:"channelFeePrice"` // 单位：分
		Status          int     `json:"status"`
		UserIP          string  `json:"userIp"`
		ExpireTime      string  `json:"expireTime"`
		SuccessTime     string  `json:"successTime"`
		ExtensionID     int64   `json:"extensionId"`
		No              string  `json:"no"`
		RefundPrice     int64   `json:"refundPrice"` // 单位：分
		ChannelUserID   string  `json:"channelUserId"`
		ChannelOrderNo  string  `json:"channelOrderNo"`
		CreateTime      string  `json:"createTime"`
	} `json:"data"`
	Msg string `json:"msg"`
}
