// Package scaffold handles the creation of files, folders and other assets.
package scaffold

import (
	"context"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"text/template"
)

type data struct {
	ProjectName string
	P5Version   string
}

func writeTemplate(entry fs.DirEntry, templateDir, folderName string, templateData data) error {
	tmpl, err := template.ParseFS(templateFS, path.Join(templateDir, entry.Name()))
	if err != nil {
		return err
	}

	outputName := strings.TrimSuffix(entry.Name(), ".tmpl")
	out, err := os.Create(filepath.Join(folderName, outputName))
	if err != nil {
		return err
	}
	defer out.Close()

	if err := tmpl.Execute(out, templateData); err != nil {
		return err
	}
	return nil
}

func CreateProject(ctx context.Context, folderName, templateType, p5Version string) (err error) {
	templateDir := path.Join("templates", templateType)
	templateData := data{
		ProjectName: folderName,
		P5Version:   p5Version,
	}

	entries, err := fs.ReadDir(templateFS, templateDir)
	if err != nil {
		return err
	}

	err = os.Mkdir(folderName, 0o755)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			os.RemoveAll(folderName)
		}
	}()
	for _, entry := range entries {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if strings.HasSuffix(entry.Name(), ".tmpl") {
			if err := writeTemplate(entry, templateDir, folderName, templateData); err != nil {
				return err
			}
		} else {
			content, err := fs.ReadFile(templateFS, path.Join(templateDir, entry.Name()))
			if err != nil {
				return err
			}
			if err := os.WriteFile(filepath.Join(folderName, entry.Name()), content, 0o666); err != nil {
				return err
			}
		}
	}
	return nil
}
