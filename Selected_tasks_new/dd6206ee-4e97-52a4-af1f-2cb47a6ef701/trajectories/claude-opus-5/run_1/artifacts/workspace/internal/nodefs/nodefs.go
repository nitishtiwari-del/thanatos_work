// Package nodefs wraps file system calls so that failures carry the same message text the
// original servers passed through from Node, for example
// "ENOENT: no such file or directory, stat '/tmp/nope'".
package nodefs

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
)

// Error is a file system failure worded like Node's.
type Error struct {
	Code    string
	Message string
	Syscall string
	Path    string
}

func (e *Error) Error() string {
	return fmt.Sprintf("%s: %s, %s '%s'", e.Code, e.Message, e.Syscall, e.Path)
}

func wrap(err error, call, path string) error {
	var errno syscall.Errno
	if !errors.As(err, &errno) {
		switch {
		case errors.Is(err, fs.ErrNotExist):
			errno = syscall.ENOENT
		case errors.Is(err, fs.ErrPermission):
			errno = syscall.EACCES
		default:
			return err
		}
	}
	code, message := describe(errno)
	return &Error{Code: code, Message: message, Syscall: call, Path: path}
}

func describe(errno syscall.Errno) (string, string) {
	switch errno {
	case syscall.ENOENT:
		return "ENOENT", "no such file or directory"
	case syscall.EACCES:
		return "EACCES", "permission denied"
	case syscall.ENOTDIR:
		return "ENOTDIR", "not a directory"
	case syscall.EISDIR:
		return "EISDIR", "illegal operation on a directory"
	case syscall.ELOOP:
		return "ELOOP", "too many symbolic links encountered"
	case syscall.ENAMETOOLONG:
		return "ENAMETOOLONG", "name too long"
	case syscall.EPERM:
		return "EPERM", "operation not permitted"
	default:
		return "EUNKNOWN", errno.Error()
	}
}

// Stat reports file information, with Node's wording on failure.
func Stat(path string) (os.FileInfo, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, wrap(err, "stat", path)
	}
	return info, nil
}

// ReadFile reads a whole file, with Node's wording on failure.
func ReadFile(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, wrap(err, "open", path)
	}
	return data, nil
}

// ReadDir lists a directory, with Node's wording on failure.
func ReadDir(path string) ([]os.DirEntry, error) {
	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, wrap(err, "scandir", path)
	}
	return entries, nil
}

// Resolve turns a path into an absolute, cleaned path the way path.resolve does.
func Resolve(path string) string {
	abs, err := filepath.Abs(path)
	if err != nil {
		return filepath.Clean(path)
	}
	return abs
}
