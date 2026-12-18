package filesystem

import "context"

// A bookLoad lasts for one attempt. Closing done publishes err to waiters.
type bookLoad struct {
	done chan struct{}
	err  error
}

func (dir *Directory) contents(ctx context.Context) (directoryEntries, error) {
	for {
		dir.mu.Lock()
		if entries := dir.entries; entries != nil {
			dir.mu.Unlock()
			return entries, nil
		}
		if load := dir.loading; load != nil {
			dir.mu.Unlock()
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-load.done:
				if load.err != nil {
					return nil, load.err
				}
				continue
			}
		}

		load := &bookLoad{done: make(chan struct{})}
		dir.loading = load
		dir.mu.Unlock()

		entries, err := dir.fs.bookEntries(ctx, dir.bookID)
		dir.mu.Lock()
		if err == nil {
			dir.entries = entries
		} else if ctx.Err() == nil {
			// Share failures, but let other readers retry an interrupted load.
			load.err = err
		}
		dir.loading = nil
		close(load.done)
		dir.mu.Unlock()
		return entries, err
	}
}
