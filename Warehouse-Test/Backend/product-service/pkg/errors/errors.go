package errors

import "fmt"

// Custom error types untuk product service
type ProductNotFoundError struct {
	ProductID uint
}

func (e *ProductNotFoundError) Error() string {
	return fmt.Sprintf("product with ID %d not found", e.ProductID)
}

type ProductHasStockError struct {
	ProductID      uint
	WarehouseStock int
	MerchantStock  int
}

func (e *ProductHasStockError) Error() string {
	return fmt.Sprintf("cannot delete product %d with existing stock: warehouse=%d, merchant=%d",
		e.ProductID, e.WarehouseStock, e.MerchantStock)
}

type WarehouseServiceError struct {
	ProductID uint
	Message   string
}

func (e *WarehouseServiceError) Error() string {
	return fmt.Sprintf("warehouse service error for product %d: %s", e.ProductID, e.Message)
}

type MerchantServiceError struct {
	ProductID uint
	Message   string
}

func (e *MerchantServiceError) Error() string {
	return fmt.Sprintf("merchant service error for product %d: %s", e.ProductID, e.Message)
}
