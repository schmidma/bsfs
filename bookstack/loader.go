package bookstack

import (
	"errors"
	"fmt"
)

type CachedLoader struct {
	api          *Api
	bookCache    map[uint64]*Book
	chapterCache map[uint64]*Entity
}

func NewBookStackLoader(api *Api) *CachedLoader {
	return &CachedLoader{
		api:          api,
		bookCache:    make(map[uint64]*Book),
		chapterCache: make(map[uint64]*Entity),
	}
}

func (l *CachedLoader) AllBooks() ([]*Entity, error) {
	return GetBooks(l.api)
}

func (l *CachedLoader) Book(id uint64) (*Book, error) {
	if book, ok := l.bookCache[id]; ok {
		return book, nil
	}

	book, err := GetBookDetails(l.api, id)
	if err != nil {
		return nil, err
	}

	l.bookCache[id] = book
	for _, child := range book.Contents {
		if child.Type == "chapter" {
			l.chapterCache[child.Id] = child
		}
	}

	return book, nil
}

func (l *CachedLoader) Chapter(id uint64) (*Entity, error) {
	if chapter, ok := l.chapterCache[id]; ok {
		return chapter, nil
	}

	// TODO - Lookup if not already loaded?
	//   Will this scenario exist?

	return nil, errors.New(fmt.Sprintf("chapter %d not found", id))
}

func (l *CachedLoader) PageContent(id uint64, exportFormat string) ([]byte, error) {
	return GetPageExport(l.api, id, exportFormat)
}
