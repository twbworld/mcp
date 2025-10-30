package user

type ServiceGroup struct {
	IndexService   IndexService
	Validator      Validator
	OpenAPIService OpenAPIService
}

func NewServiceGroup() ServiceGroup {
	return ServiceGroup{
		IndexService:   NewIndexService(),
		Validator:      &validator{},
		OpenAPIService: NewOpenAPIService(),
	}
}
