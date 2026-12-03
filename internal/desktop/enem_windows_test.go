package desktop

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gioui.org/app"

	"github.com/openlogos-local/openlogos/internal/study"
)

func TestENEMWindowsLiveWorkflow(t *testing.T) {
	if os.Getenv("OPENLOGOS_TEST_ENEM_LIVE") != "1" {
		t.Skip("set OPENLOGOS_TEST_ENEM_LIVE=1 to query the public API")
	}
	dir := t.TempDir()
	s := studio{
		window: new(app.Window), ctx: context.Background(), page: "home",
		path: filepath.Join(dir, "library.json"), results: make(chan result, 1),
		lib:  study.Library{Progress: make(map[string]*study.Progress), Provider: "sem CLI"},
		note: "anexo-inexistente.md",
	}
	s.editor.SetText("/enem 2023 linguagens 24")
	s.generate()
	s.work.Wait()
	s.collect()
	if s.lesson == nil || !s.lesson.ENEM || s.page != "reader" {
		t.Fatalf("ENEM did not open without provider or local attachments: %s", s.generationError)
	}
	lesson := *s.lesson
	card := lesson.Cards[1]
	snapshot := lessonShareSnapshot(lesson, nil)
	if err := snapshot.Validate(); err != nil {
		t.Fatal(err)
	}
	if snapshot.Lesson.Cards[1].Images[0] != card.QuestionImages[0] {
		t.Fatal("shared copy lost the ENEM illustration")
	}
	path, err := study.ExportLessonMarkdown(dir, lesson)
	if err != nil {
		t.Fatal(err)
	}
	markdown, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{"Fonte da questão na API ENEM", card.QuestionSource.URL, card.QuestionImages[0], "**Resposta E.**"} {
		if !strings.Contains(string(markdown), expected) {
			t.Errorf("Markdown missing %q", expected)
		}
	}
}
