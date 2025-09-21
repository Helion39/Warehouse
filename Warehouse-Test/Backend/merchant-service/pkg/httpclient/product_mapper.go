package httpclient

import (
	"warehouse-project-go/merchant-service/controller/response"
)

// MapProductToMerchantProduct mengkonversi ProductResponse ke MerchantProduct
func MapProductToMerchantProduct(product *ProductResponse) response.MerchantProduct {
	return response.MerchantProduct{
		ProductID:            product.ID,
		ProductName:          product.Name,
		ProductPhoto:         product.Thumbnail,
		ProductAbout:         product.About,
		ProductPrice:         int(product.Price),
		ProductCategory:      product.Category.Name,
		ProductCategoryPhoto: product.Category.Photo,
		// Field lain akan diisi oleh caller
	}
}

// MapWarehouseToMerchantProduct mengkonversi WarehouseResponse ke MerchantProduct
func MapWarehouseToMerchantProduct(warehouse *WarehouseResponse) response.MerchantProduct {
	return response.MerchantProduct{
		WarehouseID:    warehouse.ID,
		WarehouseName:  warehouse.Name,
		WarehousePhoto: warehouse.Photo,
		WarehousePhone: warehouse.Phone,
		// Field lain akan diisi oleh caller
	}
}

// MapProductsToMerchantProducts mengkonversi slice ProductResponse ke slice MerchantProduct
func MapProductsToMerchantProducts(products []ProductResponse) []response.MerchantProduct {
	var merchantProducts []response.MerchantProduct
	for _, product := range products {
		merchantProducts = append(merchantProducts, MapProductToMerchantProduct(&product))
	}
	return merchantProducts
}
