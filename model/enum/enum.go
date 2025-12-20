package enum

type DbType string

const (
	MYSQL  DbType = `mysql`
	SQLITE DbType = `sqlite3`
)

type Msg string

const (
	DefaultSuccessMsg Msg = `ok`
	DefaultFailMsg    Msg = `错误`

	ContentTypeJSON = "application/json"
)

type ResCode int8

const (
	SuccessCode   ResCode = 0
	ErrorCode     ResCode = 1
	AuthErrorCode ResCode = 2
)

// ProductStatus 定义商品状态的类型
type ProductStatus int

const (
	ProductStatusOffShelf ProductStatus = 0 // 商品下架
	ProductStatusOnShelf  ProductStatus = 1 // 商品上架
)

// ProductStatusMap 将商品状态码映射到中文描述
var ProductStatusMap = map[ProductStatus]string{
	ProductStatusOffShelf: "已下架",
	ProductStatusOnShelf:  "已上架",
}

// OrderStatus 定义订单状态的类型
type OrderStatus int

const (
	OrderStatusUnpaid   OrderStatus = 0 // 待支付
	OrderStatusPaid     OrderStatus = 1 // 已支付
	OrderStatusClosed   OrderStatus = 2 // 已关闭
	OrderStatusRefunded OrderStatus = 3 // 已退款
)

// OrderStatusMap 将订单状态码映射到中文描述
var OrderStatusMap = map[OrderStatus]string{
	OrderStatusUnpaid:   "待支付",
	OrderStatusPaid:     "已支付",
	OrderStatusClosed:   "已关闭",
	OrderStatusRefunded: "已退款",
}

// TerminalMap 订单来源映射
var TerminalMap = map[int]string{
	0:  "未知",
	10: "微信小程序",
	11: "微信公众号",
	20: "H5 网页",
	31: "手机 App",
}

// OrderTypeMap 订单类型映射
var OrderTypeMap = map[int]string{
	0: "普通订单",
	1: "秒杀订单",
	2: "砍价订单",
	3: "拼团订单",
	4: "积分商城订单",
}

// PayChannelMap 支付渠道映射
var PayChannelMap = map[string]string{
	"wx_pub":      "微信公众号支付",
	"wx_lite":     "微信小程序支付",
	"wx_app":      "微信 App 支付",
	"wx_native":   "微信 Native 支付",
	"wx_wap":      "微信 H5 支付",
	"wx_bar":      "微信付款码支付",
	"alipay_pc":   "支付宝 PC 网站支付",
	"alipay_wap":  "支付宝 Wap 网站支付",
	"alipay_app":  "支付宝 App 支付",
	"alipay_qr":   "支付宝扫码支付",
	"alipay_bar":  "支付宝条码支付",
	"wallet":      "余额支付",
}

// DeliveryTypeMap 配送方式映射
var DeliveryTypeMap = map[int]string{
	1: "快递发货",
	2: "用户自提",
}

// AfterSaleStatusMap 售后状态映射
var AfterSaleStatusMap = map[int]string{
	0:  "无售后",
	10: "申请退款中",
	20: "商家已同意退款",
	30: "等待商家收货",
	40: "等待平台退款",
	50: "退款完成",
	61: "买家取消售后",
	62: "商家拒绝退款",
	63: "商家拒绝收货",
}
