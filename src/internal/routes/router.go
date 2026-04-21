package routes

import (
	"myapp/src/internal/controller"
	"myapp/src/internal/repository"
	"myapp/src/internal/service"

	"github.com/gin-gonic/gin"
)

func SetupRouter(r *gin.Engine) {
	repo := repository.ProductRepo{}
	svc := service.ProductService{Repo: repo}
	ctrl := controller.NewProductController(svc)

	productGroup := r.Group("/products")
	ProductRoutes(productGroup, ctrl)
}
