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
