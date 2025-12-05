package bioskop

import "github.com/gin-gonic/gin"

type Service interface {
	CreateBioskop(ctx *gin.Context) (bioskop Bioskop, err error)
}

type bioskopService struct {
	repository Repository
}

func NewService(repository Repository) Service {
	return &bioskopService{
		repository,
	}
}

func (s *bioskopService) CreateBioskop(ctx *gin.Context) (bioskop Bioskop, err error) {
	var request BioskopRequest

	err = ctx.ShouldBind(&request)
	if err != nil {
		return
	}

	err = request.ValidateCreate()
	if err != nil {
		return
	}

	bioskop, err = s.repository.CreateBioskop(request)
	return
}
