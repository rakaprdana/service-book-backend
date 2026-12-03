package routes

import (
	"service-book/controllers"
	"service-book/middleware"

	"github.com/gin-gonic/gin"
)

type RepairJobRoute struct {
	controller controllers.IControllerRegistry
	group      *gin.RouterGroup
}

type IRepairJobRoute interface {
	Run()
}

func NewRepairJobRoute(
	controller controllers.IControllerRegistry,
	group *gin.RouterGroup,
) IRepairJobRoute {
	return &RepairJobRoute{
		controller: controller,
		group:      group,
	}
}

func (r *RepairJobRoute) Run() {
	group := r.group.Group("/repair-job")

	group.GET("/pagination", middleware.Authenticated(), r.controller.GetRepairJobController().GetAllWithPagination)
	group.GET("", middleware.Authenticated(), r.controller.GetRepairJobController().GetAllWithoutPagination)
	group.GET("/:uuid", middleware.Authenticated(), r.controller.GetRepairJobController().GetByUUID)
	group.POST("", middleware.Authenticated(), r.controller.GetRepairJobController().Create)
	group.PUT("/:uuid", middleware.Authenticated(), r.controller.GetRepairJobController().Update)
	group.DELETE("/:uuid", middleware.Authenticated(), r.controller.GetRepairJobController().Delete)
}
