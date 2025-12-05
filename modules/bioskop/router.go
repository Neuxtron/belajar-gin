package bioskop

import (
	"belajar-gin/common"
	"belajar-gin/databases/connection"

	"github.com/gin-gonic/gin"
)

func Initiator(router *gin.RouterGroup) {
	api := router.Group("/bioskop")
	{
		api.POST("/create", Create)
	}
}

func Create(ctx *gin.Context) {
	var (
		userRepo = NewRepository(connection.DBConnections)
		userSrv  = NewService(userRepo)
	)

	bioskop, err := userSrv.CreateBioskop(ctx)
	if err != nil {
		common.GenerateErrorResponse(ctx, err.Error())
		return
	}

	common.GenerateSuccessResponseWithData(ctx, "Successfully added bioskop", bioskop)
}
