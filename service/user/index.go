package user

type IndexService interface {
}

type indexService struct {
}

func NewIndexService() *indexService {
	return &indexService{}
}
