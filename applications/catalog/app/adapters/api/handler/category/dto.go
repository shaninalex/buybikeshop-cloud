package category

import "buybikeshop/applications/catalog/app/modules/catalog/contract"

type categoryDTO struct {
	ID          int64  `json:"id"`
	Title       string `json:"title"`
	ParentID    int64  `json:"parent_id,omitzero"`
	ParentTitle string `json:"parent_title,omitempty"`
}

func toCategoryDTO(c contract.CategoryView) categoryDTO {
	return categoryDTO{
		ID:          c.ID,
		Title:       c.Title,
		ParentID:    c.ParentID,
		ParentTitle: c.ParentTitle,
	}
}
