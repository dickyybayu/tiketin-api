package dto

type CreateCategoryRequest struct {
	Name string `json:"name" binding:"required,min=3,max=100"`
}

type UpdateCategoryRequest struct {
	Name string `json:"name" binding:"required,min=3,max=100"`
}

type CategoryResponse struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}
