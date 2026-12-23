package core

import (
	"os"
	"fmt"
)

func RenameFile(src, dst string) error {
	if src == dst {
		return fmt.Errorf("The source path and the destination path are identical, no renaming needed")
	}

	if _, err := os.Stat(src); err != nil { // Check if the source file exists
		if os.IsNotExist(err) {
			return fmt.Errorf("File doesn't exist: %s", src)
		}
		return err
	}

	if _, err := os.Stat(dst); err == nil { // Check if the destination file exists
		return fmt.Errorf("The target already exists: %s", dst)
	} else if !os.IsNotExist(err) {
		return err
	}

	return os.Rename(src, dst)
}