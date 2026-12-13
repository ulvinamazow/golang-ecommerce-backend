package productrequestdto

type ProductRequestDTO struct {
	Name        string  `json:"name" validate:"required"`
	Description string  `json:"description" validate:"required"`
	Price       float64 `json:"price" validate:"required"`
	CategoryID  int64   `json:"category_id" validate:"required"`
}
