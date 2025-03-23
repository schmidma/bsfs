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

func exportFormatToEndpoint(format string) string {
	if format == "txt" {
		return "plaintext"
	} else if format == "md" {
		return "markdown"
	}

	return format
}

func GetPageExport(api *Api, pageId uint64, exportType string) ([]byte, error) {
	typeEndpoint := exportFormatToEndpoint(exportType)
	path := fmt.Sprintf("pages/%d/export/%s", pageId, typeEndpoint)
	resp, err := Get(api, path)
	if err != nil {
		return nil, err
	}

	return io.ReadAll(resp.Body)
}
