package filesystem

import (
	"context"
	"fmt"

	"github.com/schmidma/bsfs/bookstack"
)

func (fs *BookStackFS) bookEntries(ctx context.Context, bookID uint64) (directoryEntries, error) {
	book, err := fs.client.Book(ctx, bookID)
	if err != nil {
		return nil, err
	}

	// BookStack includes chapter pages in the book response. Empty lists
	// are valid, but missing data must not be cached as an empty directory.
	if book.Contents == nil {
		return nil, fmt.Errorf("missing contents for book %d", bookID)
	}
	entries := make(directoryEntries, len(book.Contents))
	for _, child := range book.Contents {
		if child == nil {
			return nil, fmt.Errorf("null entry in book %d", bookID)
		}
		switch child.Type {
		case "chapter":
			chapter, err := fs.chapterDirectory(child)
			if err != nil {
				return nil, err
			}
			entries[child.Slug] = chapter
		case "page":
			fs.addPage(entries, child)
		default:
			return nil, fmt.Errorf("unknown entry type %q in book %d", child.Type, bookID)
		}
	}
	return entries, nil
}

func (fs *BookStackFS) chapterDirectory(chapter *bookstack.Entity) (*Directory, error) {
	if chapter.Pages == nil {
		return nil, fmt.Errorf("missing pages for chapter %d", chapter.ID)
	}
	pages := make(directoryEntries, len(chapter.Pages))
	for _, page := range chapter.Pages {
		if page == nil {
			return nil, fmt.Errorf("null page in chapter %d", chapter.ID)
		}
		fs.addPage(pages, page)
	}
	return &Directory{entries: pages}, nil
}

func (fs *BookStackFS) addPage(entries directoryEntries, page *bookstack.Entity) {
	file := &PageFile{fs: fs, pageID: page.ID}
	file.size.Store(5_000_000) // Placeholder until the first successful read.
	entries[page.Slug+"."+fs.format] = file
}
