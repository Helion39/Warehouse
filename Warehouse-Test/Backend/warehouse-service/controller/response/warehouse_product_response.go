package response

type WarehouseProductResponse struct {
	ID          uint `json:"id"`
	ProductID   uint `json:"product_id"`
	Stock       int  `json:"stock"`
	WarehouseID uint `json:"warehouse_id"`
}
