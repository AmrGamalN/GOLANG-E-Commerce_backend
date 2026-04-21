package routes

import (
	"myapp/src/internal/controller"

	"github.com/gin-gonic/gin"
)

func ProductRoutes(r *gin.RouterGroup, ctrl *controller.ProductController) {
	r.POST("/", ctrl.CreateProduct)
	r.GET("/", ctrl.GetAllProducts)
	r.GET("/:id", ctrl.GetOneProduct)
	r.PUT("/:id", ctrl.UpdateProduct)
	r.DELETE("/:id", ctrl.DeleteProduct)
}
