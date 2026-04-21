package controller

import (
	"myapp/src/internal/model"
	"myapp/src/internal/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ProductController struct {
	Service service.ProductService
}

func NewProductController(service service.ProductService) *ProductController {
	return &ProductController{Service: service}
}

func (pc *ProductController) GetAllProducts(c *gin.Context) {
	products := pc.Service.GetAllProducts()
	c.JSON(http.StatusOK, gin.H{"data": products})
}

func (pc *ProductController) CreateProduct(c *gin.Context) {
	var body model.Product

	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	product := pc.Service.CreateProduct(body)
	c.JSON(http.StatusCreated, gin.H{"data": product})
}

func (pc *ProductController) GetOneProduct(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	product, ok := pc.Service.GetOneProduct(id)

	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": product})
}

func (pc *ProductController) UpdateProduct(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var body model.Product
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	product, ok := pc.Service.UpdateProduct(id, body)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": product})
}

func (pc *ProductController) DeleteProduct(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	ok := pc.Service.DeleteProduct(id)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": "Product deleted successfully"})
}
