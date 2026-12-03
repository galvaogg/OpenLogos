package desktop

import (
	"image"
	"strings"
	"testing"
	"time"

	"gioui.org/io/input"
	"gioui.org/layout"
	"gioui.org/op"

	"github.com/openlogos-local/openlogos/internal/study"
)

func TestGoogleQuestionCardThroughGio(t *testing.T) {
	lesson := study.SampleLessons()[0]
	lesson.GoogleQuestions = true
	card := lesson.Cards[3]
	card.QuestionOrigin = study.QuestionAdapted
	card.QuestionSource = &study.QuestionSource{Title: "Prova de história", URL: "https://example.edu/prova"}
	s := studio{
		theme: studioTheme(), clicks: make(map[string]*studioButton),
		lib: study.Library{Feedback: study.FeedbackImmediate},
	}
	var router input.Router
	var ops op.Ops
	g := ctx{Now: time.Now(), Constraints: layout.Exact(image.Pt(700, 750)), Ops: &ops, Source: router.Source()}
	s.card(lesson, &study.Progress{}, card, 3)(g)
	router.Frame(&ops)
	origin, linkText, openLink := false, false, false
	for _, node := range router.AppendSemantics(nil) {
		origin = origin || strings.HasPrefix(node.Desc.Label, card.OriginLabel())
		linkText = linkText || node.Desc.Label == card.QuestionSource.URL
		openLink = openLink || node.Desc.Label == "Abrir fonte" && node.Desc.Gestures&input.ClickGesture != 0
	}
	if !origin || !linkText || !openLink {
		t.Fatalf("missing accessible origin, URL or action: %v %v %v", origin, linkText, openLink)
	}
}
