// Package scaffold handles the creation of files, folders and other assets.
package scaffold

import (
	"os"
	"path/filepath"
)

func CreateFolder(folderName string) error {
	fileName := filepath.Join(folderName, "index.html")
	var err error

	err = os.Mkdir(folderName, 0o755)
	if err != nil {
		return err
	}
	err = os.WriteFile(fileName, []byte("Hello"), 0o666)
	if err != nil {
		return err
	}
	return nil
}
