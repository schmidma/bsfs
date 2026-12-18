package filesystem

import "github.com/schmidma/bsfs/bookstack"

func bookToDirectory(entity *bookstack.Entity, f *FS) *Dir {
	return &Dir{
		name:       entity.Slug,
		entries:    nil,
		entityType: "book",
		entityId:   entity.Id,
		fs:         f,
	}
}

func chapterToDirectory(entity *bookstack.Entity, f *FS) *Dir {
	return &Dir{
		name:       entity.Slug,
		entityType: "chapter",
		entityId:   entity.Id,
		entries:    nil,
		fs:         f,
	}
}

func pageToFile(entity *bookstack.Entity, f *FS) *File {
	return &File{
		name:   entity.Slug + "." + f.options.Format,
		pageId: entity.Id,
		fs:     f,
		size:   5000000,
	}
}
