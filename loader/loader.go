package loader

import (
	"bsfs/bookstack"
	"errors"
	"fmt"
)

type BookStackCachedLoader struct {
	api          *bookstack.Api
	bookCache    map[uint64]*bookstack.Book
	chapterCache map[uint64]*bookstack.Entity
}

func NewBookStackLoader(api *bookstack.Api) *BookStackCachedLoader {
	return &BookStackCachedLoader{
		api:          api,
		bookCache:    make(map[uint64]*bookstack.Book),
		chapterCache: make(map[uint64]*bookstack.Entity),
	}
}

func (l *BookStackCachedLoader) AllBooks() ([]bookstack.Entity, error) {
	return bookstack.GetBooks(l.api)
}

func (l *BookStackCachedLoader) Book(id uint64) (*bookstack.Book, error) {
	if book, ok := l.bookCache[id]; ok {
		return book, nil
	}

	book, err := bookstack.GetBookDetails(l.api, id)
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

func (l *BookStackCachedLoader) Chapter(id uint64) (*bookstack.Entity, error) {
	if chapter, ok := l.chapterCache[id]; ok {
		return chapter, nil
	}

	// TODO - Lookup if not already loaded?
	//   Will this scenario exist?

	return nil, errors.New(fmt.Sprintf("chapter %d not found", id))
}

func (l *BookStackCachedLoader) PageContent(id uint64, exportType string) ([]byte, error) {
	return bookstack.GetPageExport(l.api, id, exportType)
}
