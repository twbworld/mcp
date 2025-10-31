package user

// ServiceGroup 移除了不再需要的 OpenAPIService 和 OrderService。
// Validator 服务暂时保留，以备将来可能的参数验证需求。
type ServiceGroup struct {
	Validator Validator
	OpenAPIService OpenAPIService
}

func NewServiceGroup() ServiceGroup {
	return ServiceGroup{
		Validator: &validator{},
	}
}
