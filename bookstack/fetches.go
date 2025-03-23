package bookstack

import (
	"fmt"
	"io"
)

func GetBooks(api *Api) ([]*Entity, error) {
	entities, err := GetListRecursive(api, "books")

	for i := range entities {
		entities[i].Type = "book"
	}

	return entities, err
}

func GetBookDetails(api *Api, bookId uint64) (*Book, error) {
	path := fmt.Sprintf("books/%d", bookId)
	book := &Book{}
	err := GetJson(api, path, book)
	return book, err
}

func GetPageExport(api *Api, pageId uint64, exportType string) ([]byte, error) {
	path := fmt.Sprintf("pages/%d/export/%s", pageId, exportType)
	reader, err := Get(api, path)
	if err != nil {
		return nil, err
	}

	return io.ReadAll(reader)
}
