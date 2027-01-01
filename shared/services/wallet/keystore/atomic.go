package keystore

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"

	"github.com/google/uuid"
)

// Write a file by replacing it in one step, so that an interruption leaves either the old contents
// or the new ones. If the file exists its mode and owner are kept, otherwise it's created with perm.
func WriteFileAtomic(path string, data []byte, perm os.FileMode) error {

	// Replace the target of a symlink rather than the link itself
	if target, err := filepath.EvalSymlinks(path); err == nil {
		path = target
	}
	existing, err := os.Stat(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}

	// The temporary file has to be in the same directory for the rename to be atomic
	tmpPath := path + ".tmp-" + uuid.NewString()
	file, err := os.OpenFile(tmpPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, perm)
	if err != nil {
		return err
	}
	if err := writeAndClose(file, data, existing); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	if err := os.Rename(tmpPath, path); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}

	// Flush the rename. The file has already been replaced, so a failure here isn't a failed write.
	if dir, err := os.Open(filepath.Dir(path)); err == nil {
		_ = dir.Sync()
		_ = dir.Close()
	}
	return nil

}

// Write and flush a file, copying the mode and owner of the file it will replace
func writeAndClose(file *os.File, data []byte, existing os.FileInfo) (err error) {

	defer func() {
		err = errors.Join(err, file.Close())
	}()

	if existing != nil {
		info, err := file.Stat()
		if err != nil {
			return err
		}
		have, haveOk := info.Sys().(*syscall.Stat_t)
		want, wantOk := existing.Sys().(*syscall.Stat_t)
		if haveOk && wantOk && (have.Uid != want.Uid || have.Gid != want.Gid) {
			if err := file.Chown(int(want.Uid), int(want.Gid)); err != nil {
				return fmt.Errorf("error keeping file owner: %w", err)
			}
		}
		if err := file.Chmod(existing.Mode().Perm()); err != nil {
			return fmt.Errorf("error keeping file mode: %w", err)
		}
	}
	if _, err := file.Write(data); err != nil {
		return err
	}
	return file.Sync()

}
