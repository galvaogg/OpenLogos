package study

import (
	"bytes"
	"regexp"
	"strings"
	"testing"
)

func TestWriteNotePDFPaginates(t *testing.T) {
	var output bytes.Buffer
	note := "# Condições\n\n- Explicação e revisão\n" + strings.Repeat("Revisão prática.\n", 90)
	if err := writeNotePDF(&output, "Probabilidade", "União e interseção", note); err != nil {
		t.Fatal(err)
	}
	data := output.Bytes()
	pages := regexp.MustCompile(`/Type /Page\b`).FindAll(data, -1)
	if !bytes.HasPrefix(data, []byte("%PDF-")) || len(pages) < 2 || !bytes.Contains(data, []byte("/ToUnicode")) {
		t.Fatalf("esperava PDF paginado com texto selecionável, páginas encontradas: %d", len(pages))
	}
}
