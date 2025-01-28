package bookstack

import "time"

type ListResponse[t Model] struct {
	Data  []t `json:"data"`
	Total int `json:"total"`
}

type Model struct {
	Id        int       `json:"id"`
	Name      string    `json:"name"`
	Slug      string    `json:"slug"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	CreatedBy int       `json:"created_by"`
	UpdatedBy int       `json:"updated_by"`
	OwnedBy   int       `json:"owned_by"`
}

type Book Model
type Chapter Model
type Page Model
