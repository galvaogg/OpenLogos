package desktop

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"
)

func studiesDir() (string, error) {
	dir := strings.TrimSpace(os.Getenv("OPENLOGOS_STUDIES_DIR"))
	if dir == "" {
		documents, err := windows.KnownFolderPath(windows.FOLDERID_Documents, windows.KF_FLAG_CREATE)
		if err != nil {
			return "", fmt.Errorf("Não foi possível localizar a pasta Documentos: %w", err)
		}
		dir = filepath.Join(documents, "OpenLogos", "Estudos")
	}
	dir, err := filepath.Abs(dir)
	if err != nil {
		return "", fmt.Errorf("Caminho inválido para a pasta Estudos: %w", err)
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", fmt.Errorf("Não foi possível criar a pasta Estudos: %w", err)
	}
	return dir, nil
}

func openStudyFolder(dir string) error {
	return windows.ShellExecute(0, windows.StringToUTF16Ptr("open"), windows.StringToUTF16Ptr(dir), nil, nil, windows.SW_SHOWNORMAL)
}
