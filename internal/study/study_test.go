package study

import (
	"path/filepath"
	"testing"
)

func TestLibraryRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "OpenLogos", "library.json")
	lib, err := LoadLibrary(path)
	if err != nil {
		t.Fatal(err)
	}
	samples := SampleLessons()
	for _, l := range samples {
		if err := ValidateLesson(l); err != nil {
			t.Fatalf("%s: %v", l.Title, err)
		}
	}
	if err := lib.AddLesson(samples[0]); err != nil {
		t.Fatal(err)
	}
	l := lib.Generated[0]
	p := lib.ProgressFor(l)
	p.Cursor = 3
	p.Visited[3] = true
	p.Answers[3] = 1
	lib.Provider, lib.Feedback = Claude, FeedbackReview
	if err := SaveLibrary(path, lib); err != nil {
		t.Fatal(err)
	}
	p.Reviewed = true
	if err := SaveLibrary(path, lib); err != nil {
		t.Fatal(err)
	}
	saved, err := LoadLibrary(path)
	if err != nil {
		t.Fatal(err)
	}
	reopened := saved.ProgressFor(l)
	if saved.Provider != Claude || saved.Feedback != FeedbackReview || len(saved.Generated) != 1 ||
		reopened.Cursor != 3 || !reopened.Visited[3] || reopened.Answers[3] != 1 || !reopened.Reviewed {
		t.Fatalf("library round trip lost state: %+v, %+v", saved, reopened)
	}
}
