// Package nodefs reproduces the error messages and path semantics of the
// Node.js file APIs the original servers rely on.
package nodefs

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
)

// Resolve is path.resolve: an absolute path stays as it is, a relative one is
// joined to the working directory.
func Resolve(p string) string {
	if filepath.IsAbs(p) {
		return filepath.Clean(p)
	}
	abs, err := filepath.Abs(p)
	if err != nil {
		return p
	}
	return abs
}

// StatErrorText renders a failed stat the way Node reports it:
// "ENOENT: no such file or directory, stat '<path>'".
func StatErrorText(err error, path string) string {
	code, reason := errnoInfo(err)
	return fmt.Sprintf("%s: %s, stat '%s'", code, reason, path)
}

// ReadDirErrorText renders a failed readdir the way Node reports it:
// "ENOENT: no such file or directory, scandir '<path>'".
func ReadDirErrorText(err error, path string) string {
	code, reason := errnoInfo(err)
	return fmt.Sprintf("%s: %s, scandir '%s'", code, reason, path)
}

// ReadFileErrorText renders a failed readFile the way Node reports it.
func ReadFileErrorText(err error, path string) string {
	code, reason := errnoInfo(err)
	return fmt.Sprintf("%s: %s, open '%s'", code, reason, path)
}

// errnoInfo maps a Go error to Node's errno code and its message.
func errnoInfo(err error) (code, reason string) {
	var errno syscall.Errno
	if wrapped, ok := err.(*fs.PathError); ok {
		e, isErrno := wrapped.Err.(syscall.Errno)
		if !isErrno {
			return "UNKNOWN", wrapped.Err.Error()
		}
		errno = e
	} else if pe, ok := err.(*os.PathError); ok {
		e, isErrno := pe.Err.(syscall.Errno)
		if !isErrno {
			return "UNKNOWN", pe.Err.Error()
		}
		errno = e
	} else {
		e, isErrno := err.(syscall.Errno)
		if !isErrno {
			return "UNKNOWN", err.Error()
		}
		errno = e
	}
	switch errno {
	case syscall.ENOENT:
		return "ENOENT", "no such file or directory"
	case syscall.EACCES:
		return "EACCES", "permission denied"
	case syscall.EPERM:
		return "EPERM", "operation not permitted"
	case syscall.ENOTDIR:
		return "ENOTDIR", "not a directory"
	case syscall.ELOOP:
		return "ELOOP", "too many levels of symbolic links"
	case syscall.ENAMETOOLONG:
		return "ENAMETOOLONG", "name too long"
	case syscall.EISDIR:
		return "EISDIR", "illegal operation on a directory"
	case syscall.EMFILE:
		return "EMFILE", "too many open files"
	case syscall.ENFILE:
		return "ENFILE", "file table overflow"
	case syscall.EIO:
		return "EIO", "i/o error"
	case syscall.EEXIST:
		return "EEXIST", "file already exists"
	case syscall.ENOSPC:
		return "ENOSPC", "no space left on device"
	case syscall.EROFS:
		return "EROFS", "read-only file system"
	case syscall.ETXTBSY:
		return "ETXTBSY", "text file busy"
	case syscall.EINVAL:
		return "EINVAL", "invalid argument"
	default:
		return "UNKNOWN", "unknown error"
	}
}
