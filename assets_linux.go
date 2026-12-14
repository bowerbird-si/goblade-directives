package directives

import (
	"fmt"
	"io/fs"
	"os"
	"strconv"
)

func openedName(file fs.File, info fs.FileInfo) (string, error) {
	if real, ok := file.(*os.File); ok {
		name, err := os.Readlink("/proc/self/fd/" + strconv.FormatUint(uint64(real.Fd()), 10))
		if err != nil {
			return "", fmt.Errorf("cannot check opened file name: %w", err)
		}
		return name, nil
	}
	return info.Name(), nil
}

func openInline(root *os.Root, name string) (fs.File, error) {
	return openRegular(root, name)
}
