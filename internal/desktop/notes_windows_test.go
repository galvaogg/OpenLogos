package desktop

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gioui.org/op"

	"github.com/openlogos-local/openlogos/internal/study"
)

func TestReaderNoteSavedOnCardNavigation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "library.json")
	lib, err := study.LoadLibrary(path)
	if err != nil {
		t.Fatal(err)
	}
	l := study.SampleLessons()[0]
	s := studio{path: path, lib: lib, lesson: &l, page: "reader"}
	p := s.lib.ProgressFor(l)
	s.loadReaderCard(l, p)
	s.noteOpen = true
	const note = "Critério: história de uso.\nTratar as duas hipóteses."
	s.noteEditor.SetText(note)
	s.tickReaderNote(ctx{Now: time.Now(), Ops: &op.Ops{}})
	if p.Notes[0] != note || s.noteDue.IsZero() {
		t.Fatal("editor did not record the note and schedule a save")
	}
	p.Cursor = 1
	s.loadReaderCard(l, p)
	if s.noteEditor.Len() != 0 || s.noteOpen || !s.noteDue.IsZero() {
		t.Fatal("previous card's note leaked into the next card")
	}
	stored, err := study.LoadLibrary(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := stored.ProgressFor(l).Notes[0]; got != note {
		t.Fatalf("reopened note = %q, want %q", got, note)
	}
	if !p.SetCardNote(0, len(l.Cards), "\n ") || len(p.Notes) != 0 {
		t.Fatal("clearing the editor should remove the note")
	}
	if p.SetCardNote(len(l.Cards), len(l.Cards), note) {
		t.Fatal("review screen must not receive a card note")
	}
}

func TestNotePreviewTruncatesRunes(t *testing.T) {
	if got := study.NotePreview("  Uma\n\t dúvida  "); got != "Uma dúvida" {
		t.Fatalf("unexpected excerpt %q", got)
	}
	short := strings.Repeat("ç", 160)
	if got := study.NotePreview(short + "é"); got != short+"…" {
		t.Fatalf("unexpected truncation %q", got)
	}
}

func TestExportCurrentNoteUsesEditorAndCreatesCopies(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("OPENLOGOS_STUDIES_DIR", dir)
	l := study.SampleLessons()[0]
	s := studio{lib: study.Library{Progress: make(map[string]*study.Progress)}, lesson: &l, page: "reader"}
	p := s.lib.ProgressFor(l)
	p.Notes = map[int]string{1: "Anotação do segundo card."}
	s.loadReaderCard(l, p)
	s.noteOpen = true
	s.exportCurrentNotePDF()
	if !s.notePDFError {
		t.Fatal("exportação deveria avisar quando a nota está vazia")
	}
	s.noteEditor.SetText("Explicação recém-digitada.")
	for range 2 {
		s.exportCurrentNotePDF()
		if s.notePDFError {
			t.Fatal(s.notePDFStatus)
		}
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 {
		t.Fatalf("esperava dois PDFs separados, encontrei %d", len(entries))
	}
	for _, entry := range entries {
		data, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if filepath.Ext(entry.Name()) != ".pdf" || !bytes.HasPrefix(data, []byte("%PDF-")) {
			t.Fatalf("arquivo inválido: %s", entry.Name())
		}
	}
}
