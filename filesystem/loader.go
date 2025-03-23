package filesystem

import "bazil.org/fuse/fs"

func loadDirectoryContents(d *Dir) error {
	if d.entityType == "book" {
		book, err := d.fs.loader.Book(d.entityId)
		if err != nil {
			return err
		}

		// Copy book children to entries
		d.entries = make(map[string]fs.Node)
		for _, child := range book.Contents {
			if child.Type == "chapter" {
				dir := chapterToDirectory(child, d.fs)
				d.entries[dir.name] = dir
			} else if child.Type == "page" {
				file := pageToFile(child, d.fs)
				d.entries[file.name] = file
			}
		}
	} else if d.entityType == "chapter" {
		chapter, err := d.fs.loader.Chapter(d.entityId)
		if err != nil {
			return err
		}

		// Copy book children to entries
		d.entries = make(map[string]fs.Node)
		for _, child := range chapter.Pages {
			file := pageToFile(child, d.fs)
			d.entries[file.name] = file
		}
	}

	return nil
}
