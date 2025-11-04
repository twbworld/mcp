package common

type ServiceGroup struct {
	McpService
}

func NewServiceGroup() ServiceGroup {
	return ServiceGroup{}
}
