package bookstack

import (
	"context"
	"fmt"
)

func (client *Client) AllBooks(ctx context.Context) ([]*Entity, error) {
	var books []*Entity
	var total int
	var lastID uint64
	for {
		// BookStack may cap count below the requested batch size.
		offset := len(books)
		path := fmt.Sprintf("books?sort=id&count=500&offset=%d", offset)
		batch := ListResponse{Total: -1} // A missing or null total is not an empty listing.
		if err := client.getJSON(ctx, path, &batch); err != nil {
			return nil, err
		}
		if batch.Data == nil || offset+len(batch.Data) > batch.Total {
			return nil, fmt.Errorf("invalid BookStack book listing at offset %d", offset)
		}
		if offset == 0 {
			total = batch.Total
		} else if batch.Total != total {
			return nil, fmt.Errorf("BookStack book count changed from %d to %d during listing", total, batch.Total)
		}
		if len(batch.Data) == 0 && offset < total {
			return nil, fmt.Errorf("BookStack returned only %d of %d books", offset, total)
		}

		for _, book := range batch.Data {
			if book == nil || book.ID <= lastID {
				return nil, fmt.Errorf("invalid or out-of-order book ID at offset %d", len(books))
			}
			lastID = book.ID
			book.Type = "book"
			books = append(books, book)
		}
		if len(books) == total {
			return books, nil
		}
	}
}

func (client *Client) Book(ctx context.Context, id uint64) (*Book, error) {
	var book Book
	if err := client.getJSON(ctx, fmt.Sprintf("books/%d", id), &book); err != nil {
		return nil, err
	}
	return &book, nil
}

func (client *Client) PageExport(ctx context.Context, id uint64, format string) ([]byte, error) {
	path := fmt.Sprintf("pages/%d/export/%s", id, exportEndpoint(format))
	return client.get(ctx, path)
}

func exportEndpoint(format string) string {
	switch format {
	case "txt":
		return "plaintext"
	case "md":
		return "markdown"
	default:
		return format
	}
}
