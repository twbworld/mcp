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

// MallResponse 通用商城API响应结构
type MallResponse[T any] struct {
	Code int    `json:"code"`
	Data T      `json:"data"`
	Msg  string `json:"msg"`
}

// MallPage 通用商城API分页结构 (新增)
// 用于接收商城API的原始分页数据
type MallPage[T any] struct {
	List  []T   `json:"list"`
	Total int64 `json:"total"`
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

// MallProductSpu 商品SPU详情结构 (对应商城API)
type MallProductSpu struct {
	ID                 int64     `json:"id"`
	Name               string    `json:"name"`
	Status             int       `json:"status"` // 1:上架 0:下架
	Price              int       `json:"price"`  // 价格(分)
	Stock              int64     `json:"stock"`
	SalesCount         int64     `json:"salesCount"`
	Introduction       string    `json:"introduction"` // 详情描述
	Description        string    `json:"description"`
	PicURL             string    `json:"picUrl"`
	ProductTagNameList []string  `json:"productTagNameList"`
	Skus               []MallSku `json:"skus"`
}

type MallSku struct {
	ID         int64         `json:"id"`
	PicURL     string        `json:"picUrl"`
	Price      int           `json:"price"`
	Stock      int           `json:"stock"`
	Properties []MallSkuProp `json:"properties"`
}

type MallSkuProp struct {
	PropertyName string `json:"propertyName"`
	ValueName    string `json:"valueName"`
}

// MallOrder 订单详情结构 (对应商城API)
type MallOrder struct {
	ID                    int64           `json:"id"`
	No                    string          `json:"no"`
	Status                int             `json:"status"`
	Type                  int             `json:"type"`            // 订单类型
	Terminal              int             `json:"terminal"`        // 订单来源
	PayChannelCode        string          `json:"payChannelCode"`  // 支付渠道
	PayTime               string          `json:"payTime"`         // 支付时间
	DeliveryType          int             `json:"deliveryType"`    // 配送方式
	AfterSaleStatus       int             `json:"afterSaleStatus"` // 售后状态
	TotalPrice            int             `json:"totalPrice"`      // 总价(分)
	PayPrice              int             `json:"payPrice"`        // 实付(分)
	CreateTime            string          `json:"createTime"`      // 创建时间(时间戳或字符串)
	ReceiverName          string          `json:"receiverName"`    // 收件人
	ReceiverMobile        string          `json:"receiverMobile"`  // 收件手机
	ReceiverAreaName      string          `json:"receiverAreaName"`
	ReceiverDetailAddress string          `json:"receiverDetailAddress"` // 详细地址
	Items                 []MallOrderItem `json:"items"`
	User                  MallUser        `json:"user"` // 买家信息
}

type MallOrderItem struct {
	SpuName    string        `json:"spuName"`
	PicUrl     string        `json:"picUrl"`
	Count      int           `json:"count"`
	Price      int           `json:"price"` // 单价(分)
	PayPrice   int           `json:"payPrice"`
	Properties []MallSkuProp `json:"properties"` // SKU属性
}

// OrderResponse 返回给Agent的订单详情
type OrderResponse struct {
	ID           string `json:"id" mcp_priority:"1.0" mcp_name:"订单ID"`
	No           string `json:"no" mcp_priority:"1.0" mcp_name:"订单号"`
	Status       string `json:"status" mcp_priority:"0.95" mcp_name:"订单状态"`
	AfterStatus  string `json:"after_status" mcp_priority:"0.95" mcp_name:"售后状态"`
	PayPrice     string `json:"pay_price" mcp_priority:"0.9" mcp_name:"实付金额"`
	TotalPrice   string `json:"total_price" mcp_priority:"0.8" mcp_name:"商品总额"`
	ItemsDesc    string `json:"items_desc" mcp_priority:"0.85" mcp_name:"商品明细"`
	Receiver     string `json:"receiver" mcp_priority:"0.7" mcp_name:"收货人姓名"`
	Mobile       string `json:"mobile" mcp_priority:"0.7" mcp_name:"收货人电话"`
	Address      string `json:"address" mcp_priority:"0.7" mcp_name:"收货地址"`
	BuyerName    string `json:"buyer_name" mcp_priority:"0.6" mcp_name:"买家昵称"`
	CreateTime   string `json:"create_time" mcp_priority:"0.6" mcp_name:"下单时间"`
	PayTime      string `json:"pay_time" mcp_priority:"0.5" mcp_name:"支付时间"`
	PayMethod    string `json:"pay_method" mcp_priority:"0.5" mcp_name:"支付方式"`
	DeliveryType string `json:"delivery_type" mcp_priority:"0.5" mcp_name:"配送方式"`
	Source       string `json:"source" mcp_priority:"0.4" mcp_name:"订单来源"`
	Type         string `json:"type" mcp_priority:"0.4" mcp_name:"订单类型"`
}

// OrderListResponse 返回给Agent的订单列表
type OrderListResponse struct {
	Total int64           `json:"total" mcp_priority:"1.0" mcp_name:"总记录数"`
	List  []OrderResponse `json:"list" mcp_priority:"0.9" mcp_name:"订单列表"`
}

// MallUser 用户信息结构 (对应商城API)
type MallUser struct {
	ID       int64     `json:"id"`
	Nickname string    `json:"nickname"`
	Avatar   string    `json:"avatar"`
	Mobile   string    `json:"mobile"`
	Sex      int       `json:"sex"`
	Point    int       `json:"point"`
	Level    MallLevel `json:"level"`
}

type MallLevel struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Level int    `json:"level"`
}

// UserResponse 返回给Agent的用户详情
type UserResponse struct {
	ID       string `json:"id" mcp_priority:"1.0" mcp_name:"用户ID"`
	Nickname string `json:"nickname" mcp_priority:"0.9" mcp_name:"昵称"`
	Mobile   string `json:"mobile" mcp_priority:"0.8" mcp_name:"手机号"`
	Level    string `json:"level" mcp_priority:"0.7" mcp_name:"会员等级"`
	Point    int    `json:"point" mcp_priority:"0.6" mcp_name:"积分"`
	Sex      string `json:"sex" mcp_priority:"0.5" mcp_name:"性别"`
}
