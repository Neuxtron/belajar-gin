package bioskop

import (
	"strconv"

	"github.com/gin-gonic/gin"
)

type Service interface {
	AllBioskop(ctx *gin.Context) (result []Bioskop, err error)
	BioskopByID(ctx *gin.Context) (result Bioskop, err error)
	CreateBioskop(ctx *gin.Context) (result Bioskop, err error)
	UpdateBioskop(ctx *gin.Context) (result Bioskop, err error)
	DeleteBioskop(ctx *gin.Context) (err error)
}

type bioskopService struct {
	repository Repository
}

func NewService(repository Repository) Service {
	return &bioskopService{
		repository,
	}
}

func (s *bioskopService) AllBioskop(ctx *gin.Context) (result []Bioskop, err error) {
	result, err = s.repository.AllBioskop()
	return
}

func (s *bioskopService) BioskopByID(ctx *gin.Context) (result Bioskop, err error) {
	id, _ := strconv.Atoi(ctx.Param("id"))
	result, err = s.repository.BioskopByID(id)
	return
}

func (s *bioskopService) CreateBioskop(ctx *gin.Context) (result Bioskop, err error) {
	var request BioskopRequest

	err = ctx.ShouldBind(&request)
	if err != nil {
		return
	}

	err = request.ValidateCreate()
	if err != nil {
		return
	}

	result, err = s.repository.CreateBioskop(request)
	return
}

func (s *bioskopService) UpdateBioskop(ctx *gin.Context) (result Bioskop, err error) {
	var request Bioskop

	err = ctx.ShouldBind(&request)
	if err != nil {
		return
	}

	result, err = s.repository.UpdateBioskop(request)
	return
}

func (s *bioskopService) DeleteBioskop(ctx *gin.Context) (err error) {
	id, _ := strconv.Atoi(ctx.Param("id"))
	err = s.repository.DeleteBioskop(id)
	return
}
