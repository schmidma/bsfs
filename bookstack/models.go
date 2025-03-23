package bookstack

import "time"

type ListResponse struct {
	Data  []*Entity `json:"data"`
	Total int       `json:"total"`
}

type Book struct {
	Id        uint64    `json:"id"`
	Name      string    `json:"name"`
	Slug      string    `json:"slug"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Contents  []*Entity `json:"contents"`
}

type Entity struct {
	Id        uint64    `json:"id"`
	Name      string    `json:"name"`
	Slug      string    `json:"slug"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Type      string    `json:"type,omitempty"`
	Pages     []*Entity `json:"pages,omitempty"`
}

type BookChild interface{}
