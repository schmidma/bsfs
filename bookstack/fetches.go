package bookstack

import (
	"fmt"
	"io"
)

func GetBooks(client *Client) ([]*Entity, error) {
	books, err := GetAllEntities(client, "books")
	for _, book := range books {
		book.Type = "book"
	}
	return books, err
}

func GetBookDetails(client *Client, bookID uint64) (*Book, error) {
	path := fmt.Sprintf("books/%d", bookID)
	book := &Book{}
	err := GetJSON(client, path, book)
	return book, err
}

func exportEndpoint(format string) string {
	if format == "txt" {
		return "plaintext"
	} else if format == "md" {
		return "markdown"
	}

	return format
}

func GetPageExport(client *Client, pageID uint64, format string) ([]byte, error) {
	path := fmt.Sprintf("pages/%d/export/%s", pageID, exportEndpoint(format))
	resp, err := Get(client, path)
	if err != nil {
		return nil, err
	}

	return io.ReadAll(resp.Body)
}
