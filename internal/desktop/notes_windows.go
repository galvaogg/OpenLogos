package desktop

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"gioui.org/font"
	"gioui.org/io/key"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"github.com/openlogos-local/openlogos/internal/study"
)

type readerState struct {
	cardLesson string
	cardIndex  int
	cardMotion time.Time
	cardShift  unit.Dp

	hintOpen       bool
	hintMotion     time.Time
	feedbackMotion time.Time

	noteOpen      bool
	noteReveal    bool
	noteMotion    time.Time
	noteDue       time.Time
	noteEditor    widget.Editor
	notesIndex    []view
	notePDFStatus string
	notePDFError  bool
}

func (s *studio) loadReaderCard(l study.Lesson, p *study.Progress) {
	if s.cardLesson == l.ID && s.cardIndex == p.Cursor {
		return
	}
	s.flushReaderNote()
	s.cardShift = 10
	if s.cardLesson == l.ID && p.Cursor < s.cardIndex {
		s.cardShift = -10
	}
	s.cardLesson, s.cardIndex, s.cardMotion = l.ID, p.Cursor, time.Now()
	s.hintOpen, s.noteOpen, s.noteReveal = false, false, false
	s.notePDFStatus, s.notePDFError = "", false
	s.hintMotion, s.feedbackMotion = time.Time{}, time.Time{}
	s.noteEditor.MaxLen = study.MaxCardNote
	s.noteEditor.SetText(p.Notes[p.Cursor])
}

func (s *studio) tickReaderNote(g ctx) {
	if s.page == "reader" && s.noteOpen && s.lesson.ID == s.cardLesson {
		for {
			if _, ok := s.noteEditor.Update(g); !ok {
				break
			}
		}
		p := s.lib.ProgressFor(*s.lesson)
		if p.SetCardNote(s.cardIndex, len(s.lesson.Cards), s.noteEditor.Text()) {
			s.noteDue = g.Now.Add(450 * time.Millisecond)
		}
	}
	if s.noteDue.IsZero() {
		return
	}
	if g.Now.Before(s.noteDue) {
		g.Execute(op.InvalidateCmd{At: s.noteDue})
	} else {
		s.flushReaderNote()
	}
}

func (s *studio) flushReaderNote() {
	if !s.noteDue.IsZero() {
		s.noteDue = time.Time{}
		s.save()
	}
}

func (s *studio) cardActions(l study.Lesson, p *study.Progress, i int) view {
	return func(g ctx) dim {
		label, a := "Escrever nota", outlineButton
		if s.noteOpen {
			label, a = "Fechar nota", activeButton
		} else if p.Notes[i] != "" {
			label = "Minha nota"
		}
		id := fmt.Sprintf("note:%s:%d", l.ID, i)
		return row(g, s.button(id, label, "", a, func() {
			s.noteOpen = !s.noteOpen
			if s.noteOpen {
				s.noteMotion = g.Now
				g.Execute(key.FocusCmd{Tag: &s.noteEditor})
			} else {
				s.flushReaderNote()
			}
		}), gap(8), s.button("deepen:"+id, "Aprofundar com IA", "spark", quietButton, func() {
			s.studyFromCard(l, i, "/aprofundar")
		}))
	}
}

func (s *studio) layoutNoteEditor(g ctx) dim {
	return enter(g, s.noteMotion, 0, 5, func(g ctx) dim {
		return glass(g, 13, wide(inset(12, func(g ctx) dim {
			status, tint := "Salvamento automático neste dispositivo.", subtle
			if !s.noteDue.IsZero() {
				status = "Salvando…"
			} else if s.localWarning != "" {
				status, tint = s.localWarning, bad
			} else if s.noteEditor.Len() > 0 {
				status = "Nota salva neste dispositivo."
			}
			items := []view{wide(func(g ctx) dim {
				border := line
				if g.Source.Focused(&s.noteEditor) {
					border = accent
				}
				return box(g, canvas, border, 9, inset(11, func(g ctx) dim {
					g.Constraints.Max.Y = min(g.Constraints.Max.Y, g.Dp(144))
					g.Constraints.Min.Y = min(g.Constraints.Max.Y, g.Dp(76))
					e := material.Editor(s.theme, &s.noteEditor, "Registre uma dúvida, um exemplo ou sua explicação.")
					e.TextSize, e.HintColor = 15, subtle
					semantic.LabelOp("Nota deste card").Add(g.Ops)
					return e.Layout(g)
				}))
			}), gap(7), func(g ctx) dim {
				return (layout.Flex{Alignment: layout.Middle}).Layout(g,
					layout.Flexed(1, s.label(status, 12, tint, font.Normal)),
					layout.Rigid(s.button("export-note-pdf", "Exportar PDF", "", quietButton, s.exportCurrentNotePDF)),
				)
			}}
			if s.notePDFStatus != "" {
				color := good
				if s.notePDFError {
					color = bad
				}
				items = append(items, gap(4), s.label(s.notePDFStatus, 12, color, font.Normal))
			}
			return column(g, items...)
		})))
	})
}

func (s *studio) exportCurrentNotePDF() {
	l := s.lesson
	if l == nil || l.ID != s.cardLesson || s.cardIndex < 0 || s.cardIndex >= len(l.Cards) {
		return
	}
	note := s.noteEditor.Text()
	if strings.TrimSpace(note) == "" {
		s.notePDFStatus, s.notePDFError = "Escreva uma nota antes de exportar.", true
		return
	}
	dir, err := studiesDir()
	if err == nil {
		cardTitle := l.Cards[s.cardIndex].Title
		var file string
		file, err = study.ExportNotePDF(dir, l.Title, cardTitle, note)
		if err == nil {
			s.notePDFStatus, s.notePDFError = "Salvo em Estudos · "+filepath.Base(file), false
			return
		}
	}
	s.notePDFStatus, s.notePDFError = err.Error(), true
}

func (s *studio) notesView() []view {
	if s.notesIndex != nil {
		return s.notesIndex
	}
	items := []view{gap(24), s.title("Minhas notas", 34), gap(14)}
	for _, lessons := range [][]study.Lesson{s.lib.Generated, s.samples} {
		for _, l := range lessons {
			p := s.lib.Progress[l.ID]
			if p == nil {
				continue
			}
			links := s.noteLinks(l, p, "index")
			if len(links) != 0 {
				items = append(items, s.label(l.Title, 19, ink, font.SemiBold), gap(8))
				items = append(items, links...)
				items = append(items, gap(12))
			}
		}
	}
	if len(items) == 3 {
		items = append(items, s.label("Abra um card e escolha Escrever nota para guardar suas ideias aqui.", 15, muted, font.Normal),
			gap(14), func(g ctx) dim {
				return s.button("notes-study", "Ir ao estúdio", "right", outlineButton, func() { s.goTo("home") })(g)
			})
	}
	s.notesIndex = append(items, gap(24))
	return s.notesIndex
}

func (s *studio) noteLinks(l study.Lesson, p *study.Progress, scope string) []view {
	var items []view
	for i, c := range l.Cards {
		value := study.NotePreview(p.Notes[i])
		if value == "" {
			continue
		}
		id := fmt.Sprintf("note-%s:%s:%d", scope, l.ID, i)
		items = append(items, func(g ctx) dim {
			return s.control(g, id, "Abrir nota de "+c.Title, outlineButton, func() {
				if s.page != "reader" {
					s.open(l)
				}
				s.jump(i)
				s.noteOpen, s.noteReveal, s.noteMotion = true, true, g.Now
			}, wide(inset(11, func(g ctx) dim {
				return column(g, s.label(c.Title, 15, ink, font.SemiBold), gap(3), s.label(value, 14, muted, font.Normal))
			})))
		}, gap(7))
	}
	return items
}
