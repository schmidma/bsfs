package filesystem

import "github.com/schmidma/bsfs/bookstack"

func bookToDirectory(book *bookstack.Entity, fs *BookStackFS) *Directory {
	return &Directory{
		name:       book.Slug,
		entityType: "book",
		entityID:   book.ID,
		fs:         fs,
	}
}

func chapterToDirectory(chapter *bookstack.Entity, fs *BookStackFS) *Directory {
	return &Directory{
		name:       chapter.Slug,
		entityType: "chapter",
		entityID:   chapter.ID,
		fs:         fs,
	}
}

func pageToFile(page *bookstack.Entity, fs *BookStackFS) *PageFile {
	return &PageFile{
		name:   page.Slug + "." + fs.options.Format,
		pageID: page.ID,
		fs:     fs,
		size:   5_000_000, // Placeholder until the first read.
	}
}
