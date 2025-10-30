package user

type ServiceGroup struct {
	IndexService IndexService
	Validator    Validator
}

func NewServiceGroup() ServiceGroup {
	return ServiceGroup{
		IndexService: NewIndexService(),
		Validator:    &validator{},
	}
}
