package desktop

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"gioui.org/font"
	"gioui.org/io/key"
	"gioui.org/layout"
	"golang.org/x/text/unicode/norm"

	"github.com/openlogos-local/openlogos/internal/study"
)

type studyAttachment struct {
	label, text string
}

type generationDraft struct {
	prompt, file, folder string
	card                 studyAttachment
}

type studyTurn struct {
	prompt  string
	lesson  study.Lesson
	boardID string
}

type studySection struct {
	lesson *study.Lesson
	index  int
}

func (section studySection) attachment() studyAttachment {
	card := section.lesson.Cards[section.index]
	return studyAttachment{
		label: fmt.Sprintf("Card %d · %s", section.index+1, card.Title),
		text:  fmt.Sprintf("Lição: %s\nCard: %s\n%s\n%s", section.lesson.Title, card.Title, card.Body, card.Question),
	}
}

func (s *studio) currentDraft() generationDraft {
	return generationDraft{
		prompt: strings.TrimSpace(s.editor.Text()), file: s.note,
		folder: s.foldersUI.destination, card: s.cardSource,
	}
}

func (s *studio) studyFromCard(l study.Lesson, i int, command string) {
	s.flushReaderNote()
	attachment := (studySection{lesson: &l, index: i}).attachment()
	if note := s.lib.ProgressFor(l).Notes[i]; note != "" {
		attachment.label += " + anotação"
		attachment.text += "\n\nAnotação pessoal:\n" + note
	}
	s.note, s.cardSource = "", attachment
	s.generationError, s.showCommands = "", false
	s.editor.SetText(command + " " + l.Title + " · " + l.Cards[i].Title)
	s.editor.SetCaret(s.editor.Len(), s.editor.Len())
	s.goTo("home")
}

func hasStudyOptions(prompt string) bool {
	parts := strings.Fields(prompt)
	return len(parts) > 0 && study.SupportsOptions(strings.ToLower(parts[0]))
}

func sectionQuery(prompt string) (prefix, query string, ok bool) {
	at := strings.LastIndexByte(prompt, '@')
	if at <= 0 || !hasStudyOptions(prompt) {
		return "", "", false
	}
	before, _ := utf8.DecodeLastRuneInString(prompt[:at])
	if !unicode.IsSpace(before) {
		return "", "", false
	}
	return prompt[:at], strings.TrimSpace(prompt[at+1:]), true
}

func sectionSearchText(value string) string {
	value = strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Mn, r) {
			return -1
		}
		return unicode.ToLower(r)
	}, norm.NFD.String(value))
	return strings.Join(strings.FieldsFunc(value, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	}), " ")
}

func (s *studio) studySections(query string, exact bool) []studySection {
	query = sectionSearchText(query)
	if exact && query == "" {
		return nil
	}
	terms := strings.Fields(query)
	var results []studySection
	for _, searchBody := range []bool{false, true} {
		for _, shelf := range [][]study.Lesson{s.lib.Generated, s.samples} {
			for i := range shelf {
				lesson := &shelf[i]
				for j, card := range lesson.Cards {
					haystack := sectionSearchText(card.Title)
					if searchBody {
						haystack += " " + sectionSearchText(card.Body)
					}
					matches := haystack == query
					if !exact {
						matches = true
						for _, term := range terms {
							matches = matches && strings.Contains(haystack, term)
						}
					}
					if matches {
						results = append(results, studySection{lesson, j})
						if len(results) == 5 {
							return results
						}
					}
				}
			}
		}
		if exact || len(results) > 0 {
			break
		}
	}
	return results
}

func (s *studio) composerStudyOptions(g ctx) dim {
	if s.stop != nil || !hasStudyOptions(s.editor.Text()) {
		return dim{}
	}
	levels := make([]view, 0, 5)
	for _, option := range study.DifficultyOptions {
		a := outlineButton
		if s.difficulty == option.Value {
			a = activeButton
		}
		if len(levels) > 0 {
			levels = append(levels, gap(5))
		}
		levels = append(levels, s.button("difficulty:"+option.Label, option.Label, "", a, func() {
			s.difficulty = option.Value
		}))
	}
	items := []view{gap(10), s.label("Dificuldade", 13, muted, font.SemiBold), gap(5), func(g ctx) dim { return row(g, levels...) }}
	if prefix, query, ok := sectionQuery(s.editor.Text()); ok {
		items = append(items, gap(10), s.label("Seções da biblioteca", 13, muted, font.SemiBold), gap(4))
		matches := s.studySections(query, false)
		for _, match := range matches {
			card := match.lesson.Cards[match.index]
			id := fmt.Sprintf("mention:%s:%d", match.lesson.ID, match.index)
			items = append(items, wide(s.button(id, card.Title+" · "+match.lesson.Title, "book", quietButton, func() {
				s.cardSource = match.attachment()
				s.editor.SetText(prefix + card.Title + " ")
				s.editor.SetCaret(s.editor.Len(), s.editor.Len())
				s.generationError = ""
				g.Execute(key.FocusCmd{Tag: &s.editor})
			})))
		}
		if len(matches) == 0 {
			items = append(items, s.label("Nenhuma seção encontrada.", 14, muted, font.Normal))
		}
	} else if s.cardSource.label == "" {
		items = append(items, gap(7), s.label("Digite @ para citar uma seção da biblioteca.", 13, muted, font.Normal))
	}
	return column(g, items...)
}

func (s *studio) commandMenu(g ctx) dim {
	if s.stop != nil {
		return dim{}
	}
	draft := strings.TrimLeftFunc(s.editor.Text(), unicode.IsSpace)
	prefix := ""
	if strings.HasPrefix(draft, "/") && strings.IndexFunc(draft, unicode.IsSpace) < 0 {
		prefix = strings.ToLower(draft)
	} else if !s.showCommands {
		return dim{}
	}
	var options []view
	for _, command := range study.Commands {
		if prefix != "" && !s.showCommands && !strings.HasPrefix(command.Name, prefix) {
			continue
		}
		options = append(options, wide(s.commandOption(command)))
	}
	if len(options) == 0 {
		return padding(8, 0, 0, s.label("Comando desconhecido. Clique em / para ver os disponíveis.", 13, muted, font.Normal))(g)
	}
	return padding(8, 0, 0, func(g ctx) dim {
		return box(g, panel, line, 11, wide(inset(4, func(g ctx) dim { return column(g, options...) })))
	})(g)
}

func (s *studio) commandOption(command study.Command) view {
	return func(g ctx) dim {
		return s.control(g, "command:"+command.Name, command.Name+" · "+command.Description, quietButton, func() {
			subject := strings.TrimSpace(s.editor.Text())
			if strings.HasPrefix(subject, "/") {
				if space := strings.IndexFunc(subject, unicode.IsSpace); space >= 0 {
					subject = strings.TrimSpace(subject[space:])
				} else {
					subject = ""
				}
			}
			s.editor.SetText(command.Name + " " + subject)
			s.editor.SetCaret(s.editor.Len(), s.editor.Len())
			s.generationError, s.showCommands = "", false
			g.Execute(key.FocusCmd{Tag: &s.editor})
		}, wide(padding(7, 9, 7, func(g ctx) dim {
			return (layout.Flex{Alignment: layout.Middle}).Layout(g,
				layout.Rigid(fixedWidth(135, s.label(command.Name, 14, accent, font.SemiBold))),
				layout.Flexed(1, s.label(command.Description, 13, muted, font.Normal)),
			)
		})))
	}
}

func (s *studio) chatHistory() []view {
	if len(s.chat) == 0 {
		return nil
	}
	items := []view{s.label("Nesta conversa", 20, ink, font.SemiBold), gap(10)}
	for _, turn := range s.chat {
		if turn.boardID != "" {
			if b := s.lib.Board(turn.boardID); b != nil {
				items = append(items, s.label(turn.prompt, 14, muted, font.SemiBold), gap(5), s.boardTile(*b), gap(15))
			}
			continue
		}
		items = append(items, s.label(turn.prompt, 14, muted, font.SemiBold), gap(5),
			s.lessonTile(turn.lesson, false), gap(15))
	}
	return append(items, gap(10))
}
