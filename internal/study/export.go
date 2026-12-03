package study

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode"
)

func WriteExport(dir, prefix, title, extension string, write func(io.Writer) error) (string, error) {
	title = strings.Join(strings.FieldsFunc(title, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}), "-")
	stem := prefix
	if chars := []rune(title); len(chars) > 0 {
		stem += "-" + string(chars[:min(60, len(chars))])
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return "", fmt.Errorf("Não foi possível abrir a pasta Estudos: %w", err)
	}
	defer root.Close()
	name := stem + "." + extension
	for copy := 2; ; copy++ {
		file, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if errors.Is(err, os.ErrExist) {
			name = fmt.Sprintf("%s-%d.%s", stem, copy, extension)
			continue
		}
		if err != nil {
			return "", fmt.Errorf("Não foi possível criar o arquivo: %w", err)
		}
		writeErr := write(file)
		if err := errors.Join(writeErr, file.Close()); err != nil {
			return "", fmt.Errorf("Não foi possível salvar o arquivo: %w", errors.Join(err, root.Remove(name)))
		}
		return filepath.Join(dir, name), nil
	}
}
