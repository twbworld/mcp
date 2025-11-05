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
