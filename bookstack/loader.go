package bookstack

import "fmt"

type CachedLoader struct {
	client       *Client
	bookCache    map[uint64]*Book
	chapterCache map[uint64]*Entity
}

func NewCachedLoader(client *Client) *CachedLoader {
	return &CachedLoader{
		client:       client,
		bookCache:    make(map[uint64]*Book),
		chapterCache: make(map[uint64]*Entity),
	}
}

func (loader *CachedLoader) AllBooks() ([]*Entity, error) {
	return GetBooks(loader.client)
}

func (loader *CachedLoader) Book(id uint64) (*Book, error) {
	if book, ok := loader.bookCache[id]; ok {
		return book, nil
	}

	book, err := GetBookDetails(loader.client, id)
	if err != nil {
		return nil, err
	}

	loader.bookCache[id] = book
	for _, child := range book.Contents {
		if child.Type == "chapter" {
			loader.chapterCache[child.ID] = child
		}
	}

	return book, nil
}

// Chapter requires the parent book to be loaded first. It never calls the API.
func (loader *CachedLoader) Chapter(id uint64) (*Entity, error) {
	if chapter, ok := loader.chapterCache[id]; ok {
		return chapter, nil
	}
	return nil, fmt.Errorf("chapter %d not found", id)
}

func (loader *CachedLoader) PageExport(id uint64, format string) ([]byte, error) {
	return GetPageExport(loader.client, id, format)
}
