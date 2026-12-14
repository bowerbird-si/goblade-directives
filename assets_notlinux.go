//go:build !linux

package directives

import (
	"fmt"
	"io/fs"
	"os"
)

func openedName(_ fs.File, info fs.FileInfo) (string, error) {
	return info.Name(), nil
}

// Without a descriptor path, require a regular final path component and
// compare its identity after the confined open. Parent links stay under Root.
func openInline(root *os.Root, name string) (fs.File, error) {
	before, err := root.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !before.Mode().IsRegular() {
		return nil, fmt.Errorf("inline asset must name a regular file")
	}
	file, err := openRegular(root, name)
	if err != nil {
		return nil, err
	}
	info, err := file.Stat()
	if err != nil || !os.SameFile(before, info) {
		_ = file.Close()
		return nil, fmt.Errorf("inline asset changed while opening")
	}
	return file, nil
}
