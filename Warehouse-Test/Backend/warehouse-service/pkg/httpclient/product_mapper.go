package httpclient

import (
	"warehouse-project-go/warehouse-service/controller/response"
)

// MapProductToWarehouseProduct mengkonversi ProductResponse ke WarehouseProduct
func MapProductToWarehouseProduct(product *ProductResponse) response.WarehouseProduct {
	return response.WarehouseProduct{
		ProductID:            product.ID,
		ProductName:          product.Name,
		ProductPhoto:         product.Thumbnail,
		ProductAbout:         product.About,
		ProductPrice:         int(product.Price),
		ProductCategory:      product.Category.Name,
		ProductCategoryPhoto: product.Category.Photo,
	}
}

// MapProductsToWarehouseProducts mengkonversi slice ProductResponse ke slice WarehouseProduct
func MapProductsToWarehouseProducts(products []ProductResponse) []response.WarehouseProduct {
	var warehouseProducts []response.WarehouseProduct
	for _, product := range products {
		warehouseProducts = append(warehouseProducts, MapProductToWarehouseProduct(&product))
	}
	return warehouseProducts
}
