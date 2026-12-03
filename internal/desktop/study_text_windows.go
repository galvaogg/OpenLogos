package desktop

import (
	"strings"

	"gioui.org/font"
	"gioui.org/io/semantic"
	"gioui.org/unit"
	"gioui.org/x/styledtext"
)

func (s *studio) studyText(value string, size unit.Sp) view {
	if !strings.Contains(value, "**") {
		return s.label(value, size, muted, font.Normal)
	}
	spans := studyTextSpans(value, size, s.theme.Face)
	var spoken strings.Builder
	for _, span := range spans {
		spoken.WriteString(span.Content)
	}
	label := spoken.String()
	return func(g ctx) dim {
		semantic.LabelOp(label).Add(g.Ops)
		return styledtext.Text(s.theme.Shaper, spans...).Layout(g, nil)
	}
}

func studyTextSpans(value string, size unit.Sp, face font.Typeface) []styledtext.SpanStyle {
	var spans []styledtext.SpanStyle
	add := func(content string, emphasized bool) {
		if content == "" {
			return
		}
		span := styledtext.SpanStyle{Content: content, Size: size, Color: muted, Font: font.Font{Typeface: face}}
		if emphasized {
			span.Font.Weight, span.Color = font.Bold, accent
		}
		spans = append(spans, span)
	}
	for {
		before, after, open := strings.Cut(value, "**")
		term, rest, closed := strings.Cut(after, "**")
		if !open || !closed {
			add(value, false)
			return spans
		}
		if term == "" || strings.TrimSpace(term) != term || strings.ContainsRune(term, '\n') {
			add(before+"**", false)
			value = after
			continue
		}
		add(before, false)
		add(term, true)
		value = rest
	}
}
