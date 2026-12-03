package desktop

import (
	"strings"
	"testing"

	"gioui.org/font"
)

func TestStudyKeywordEmphasis(t *testing.T) {
	spans := studyTextSpans("A **união** e a **interseção**; marcador **solto", 17, "Segoe UI")
	var plain strings.Builder
	var highlighted []string
	for _, span := range spans {
		plain.WriteString(span.Content)
		if span.Font.Weight == font.Bold {
			highlighted = append(highlighted, span.Content)
		}
	}
	if plain.String() != "A união e a interseção; marcador **solto" || strings.Join(highlighted, ", ") != "união, interseção" {
		t.Fatalf("plain=%q highlighted=%v", plain.String(), highlighted)
	}
}
