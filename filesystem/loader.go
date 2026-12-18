package filesystem

import (
	"context"

	fusefs "bazil.org/fuse/fs"
)

func loadDirectoryContents(ctx context.Context, dir *Directory) error {
	switch dir.entityType {
	case "book":
		book, err := dir.fs.loader.Book(ctx, dir.entityID)
		if err != nil {
			return err
		}

		dir.entries = make(map[string]fusefs.Node)
		for _, child := range book.Contents {
			switch child.Type {
			case "chapter":
				chapterDir := chapterToDirectory(child, dir.fs)
				dir.entries[chapterDir.name] = chapterDir
			case "page":
				file := pageToFile(child, dir.fs)
				dir.entries[file.name] = file
			}
		}
	case "chapter":
		chapter, err := dir.fs.loader.Chapter(dir.entityID)
		if err != nil {
			return err
		}

		dir.entries = make(map[string]fusefs.Node)
		for _, page := range chapter.Pages {
			file := pageToFile(page, dir.fs)
			dir.entries[file.name] = file
		}
	}

	return nil
}
