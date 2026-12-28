package powerwalk

import (
	"os"
	"path/filepath"
	"sync"
)

// DefaultConcurrentWalks is the default number of files that will be walked at the
// same time when the Walk function is called.
// To use a value other than this one, use the WalkLimit function.
const DefaultConcurrentWalks int = 100

// Walk walks the file tree rooted at root, calling walkFn for each file or
// directory in the tree, including root. All errors that arise visiting files
// and directories are filtered by walkFn. The output is non-deterministic.
// WalkLimit does not follow symbolic links.
//
// For each file and directory encountered, Walk will trigger a new Go routine
// allowing you to handle each item concurrently.  A maximum of DefaultConcurrentWalks
// walkFns will be called at any one time.
func Walk(root string, walkFn filepath.WalkFunc) error {
	return WalkLimit(root, walkFn, DefaultConcurrentWalks)
}

// WalkLimit walks the file tree rooted at root, calling walkFn for each file or
// directory in the tree, including root. All errors that arise visiting files
// and directories are filtered by walkFn. The output is non-deterministic.
// WalkLimit does not follow symbolic links.
//
// For each file and directory encountered, Walk will trigger a new Go routine
// allowing you to handle each item concurrently.  A maximum of limit walkFns will
// be called at any one time.
func WalkLimit(root string, walkFn filepath.WalkFunc, limit int) error {

	// make sure limit is sensible
	if limit < 1 {
		panic("powerwalk: limit must be greater than zero.")
	}

	files := make(chan *walkArgs)
	done := make(chan struct{})
	var workers sync.WaitGroup
	var firstError sync.Once
	var walkErr error

	workers.Add(limit)
	for i := 0; i < limit; i++ {
		go func() {
			defer workers.Done()
			for file := range files {
				select {
				case <-done:
					return
				default:
				}
				if err := walkFn(file.path, file.info, file.err); err != nil {
					firstError.Do(func() {
						walkErr = err
						close(done)
					})
					return
				}
			}
		}()
	}

	// Stop dispatching even if all workers have returned an error.
	filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
		select {
		case <-done:
			return walkErr
		case files <- &walkArgs{path: p, info: info, err: err}:
			return nil
		}
	})
	close(files)
	workers.Wait()
	return walkErr
}

// walkArgs holds the arguments that were passed to the Walk or WalkLimit
// functions.
type walkArgs struct {
	path string
	info os.FileInfo
	err  error
}
