package repository

import "myapp/src/internal/model"

type ProductRepo struct {
	Products []model.Product
}

func (r *ProductRepo) CreateProduct(body model.Product) model.Product {
	body.ID = len(r.Products) + 1
	r.Products = append(r.Products, body)
	return body
}

func (r *ProductRepo) GetAllProducts() []model.Product {
	return r.Products
}

func (r *ProductRepo) GetOneProduct(id int) (model.Product, bool) {
	for _, product := range r.Products {
		if product.ID == id {
			return product, true
		}
	}
	return model.Product{}, false
}

func (r *ProductRepo) UpdateProduct(id int, body model.Product) (model.Product, bool) {
	for i := range r.Products {
		if r.Products[i].ID == id {
			r.Products[i].Name = body.Name
			r.Products[i].Price = body.Price
			return r.Products[i], true
		}
	}
	return model.Product{}, false
}

func (r *ProductRepo) DeleteProduct(id int) bool {
	for i, product := range r.Products {
		if product.ID == id {
			r.Products = append(r.Products[:i], r.Products[i+1:]...)
			return true
		}
	}
	return false
}
