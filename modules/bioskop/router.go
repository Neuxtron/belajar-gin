package bioskop

import (
	"belajar-gin/common"
	"belajar-gin/databases/connection"

	"github.com/gin-gonic/gin"
)

func Initiator(router *gin.RouterGroup) {
	api := router.Group("/bioskop")
	{
		api.GET("/", All)
		api.GET("/:id", Single)
		api.POST("/create", Create)
		api.PUT("/update", Update)
		api.DELETE("/delete/:id", Delete)
	}
}

func All(ctx *gin.Context) {
	var (
		userRepo = NewRepository(connection.DBConnections)
		userSrv  = NewService(userRepo)
	)

	bioskop, err := userSrv.AllBioskop(ctx)
	if err != nil {
		common.GenerateErrorResponse(ctx, err.Error())
		return
	}

	common.GenerateSuccessResponseWithData(ctx, "Successfully get all bioskop", bioskop)
}

func Single(ctx *gin.Context) {
	var (
		userRepo = NewRepository(connection.DBConnections)
		userSrv  = NewService(userRepo)
	)

	bioskop, err := userSrv.BioskopByID(ctx)
	if err != nil {
		common.GenerateErrorResponse(ctx, err.Error())
		return
	}

	common.GenerateSuccessResponseWithData(ctx, "Successfully get single bioskop", bioskop)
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

func Update(ctx *gin.Context) {
	var (
		userRepo = NewRepository(connection.DBConnections)
		userSrv  = NewService(userRepo)
	)

	bioskop, err := userSrv.UpdateBioskop(ctx)
	if err != nil {
		common.GenerateErrorResponse(ctx, err.Error())
		return
	}

	common.GenerateSuccessResponseWithData(ctx, "Successfully updated bioskop", bioskop)
}

func Delete(ctx *gin.Context) {
	var (
		userRepo = NewRepository(connection.DBConnections)
		userSrv  = NewService(userRepo)
	)

	err := userSrv.DeleteBioskop(ctx)
	if err != nil {
		common.GenerateErrorResponse(ctx, err.Error())
		return
	}

	common.GenerateSuccessResponseWithData(ctx, "Successfully deleted bioskop", nil)
}
