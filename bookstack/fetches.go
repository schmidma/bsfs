package bookstack

import "fmt"

func GetBooks(api *Api) ([]Entity, error) {
	entities, err := GetListRecursive(api, "books")

	for i := range entities {
		entities[i].Type = "book"
	}

	return entities, err
}

func GetBookDetails(api *Api, bookId uint64) (*Book, error) {
	path := fmt.Sprintf("books/%d", bookId)
	book := &Book{}
	err := Get(api, path, book)
	return book, err
}
