package service

import (
	"myapp/src/internal/model"
	"myapp/src/internal/repository"
)

type ProductService struct {
	Repo repository.ProductRepo
}

func (s *ProductService) GetAllProducts() []model.Product {
	return s.Repo.GetAllProducts()
}

func (s *ProductService) GetOneProduct(id int) (model.Product, bool) {
	return s.Repo.GetOneProduct(id)
}

func (s *ProductService) CreateProduct(body model.Product) model.Product {
	return s.Repo.CreateProduct(body)
}

func (s *ProductService) UpdateProduct(id int, body model.Product) (model.Product, bool) {
	return s.Repo.UpdateProduct(id, body)
}

func (s *ProductService) DeleteProduct(id int) bool {
	return s.Repo.DeleteProduct(id)
}
