package share

import (
	"errors"
	"math"
	"net/url"
	"strings"
	"unicode/utf8"
)

const MaxSnapshotBytes = 512 * 1024

type Snapshot struct {
	Title  string  `json:"title"`
	Kind   string  `json:"kind"`
	Lesson *Lesson `json:"lesson,omitempty"`
	Board  *Board  `json:"board,omitempty"`
}

type Lesson struct {
	Topic   string   `json:"topic"`
	Summary string   `json:"summary"`
	Cards   []Card   `json:"cards"`
	Sources []string `json:"sources"`
}

type Card struct {
	Title       string   `json:"title"`
	Body        string   `json:"body"`
	Question    string   `json:"question"`
	Options     []string `json:"options"`
	Correct     int      `json:"correct"`
	Explanation string   `json:"explanation"`
	Hint        string   `json:"hint,omitempty"`
	Note        string   `json:"note,omitempty"`
	SourceTitle string   `json:"sourceTitle,omitempty"`
	SourceURL   string   `json:"sourceURL,omitempty"`
	Images      []string `json:"images,omitempty"`
}

type Board struct {
	Nodes []Node `json:"nodes"`
	Edges []Edge `json:"edges"`
}

type Node struct {
	ID     string  `json:"id"`
	Label  string  `json:"label"`
	Detail string  `json:"detail"`
	Shape  string  `json:"shape"`
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
}

type Edge struct {
	From   string  `json:"from"`
	To     string  `json:"to"`
	Label  string  `json:"label"`
	Points []Point `json:"points,omitempty"`
}

type Point struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

func (s Snapshot) Validate() error {
	if !validText(s.Title, 200, false) {
		return errors.New("Título do compartilhamento inválido.")
	}
	switch {
	case s.Kind == "lesson" && s.Lesson != nil && s.Board == nil:
		return s.Lesson.validate()
	case s.Kind == "board" && s.Board != nil && s.Lesson == nil:
		return s.Board.validate()
	default:
		return errors.New("Tipo de conteúdo inválido.")
	}
}

func (l Lesson) validate() error {
	if !validText(l.Topic, 200, true) || !validText(l.Summary, 4096, true) ||
		len(l.Cards) == 0 || len(l.Cards) > 80 || len(l.Sources) > 80 {
		return errors.New("Dados da lição inválidos.")
	}
	for _, source := range l.Sources {
		if !validText(source, 2048, false) {
			return errors.New("Referência inválida.")
		}
	}
	for _, c := range l.Cards {
		if !validText(c.Title, 200, false) || !validText(c.Body, 16384, true) || !validText(c.Note, 16384, true) ||
			!validText(c.Question, 4096, true) || !validText(c.Hint, 4096, true) || !validText(c.Explanation, 4096, true) ||
			!validText(c.SourceTitle, 200, true) || c.SourceURL != "" && !validLink(c.SourceURL) {
			return errors.New("Card inválido.")
		}
		if c.Question != "" && (len(c.Options) < 2 || len(c.Options) > 10 || c.Correct < 0 || c.Correct >= len(c.Options)) ||
			c.Question == "" && len(c.Options) != 0 {
			return errors.New("Exercício inválido.")
		}
		for _, option := range c.Options {
			if !validText(option, 2048, false) {
				return errors.New("Alternativa inválida.")
			}
		}
		if len(c.Images) > 12 || len(c.Images) > 0 && c.Question == "" {
			return errors.New("Imagens da questão inválidas.")
		}
		for _, image := range c.Images {
			if !validLink(image) {
				return errors.New("Link de imagem inválido.")
			}
		}
	}
	return nil
}

func (b Board) validate() error {
	if len(b.Nodes) > 100 || len(b.Edges) > 200 {
		return errors.New("O quadro excede o limite de elementos.")
	}
	ids := make(map[string]bool, len(b.Nodes))
	for _, n := range b.Nodes {
		if !validText(n.ID, 64, false) || ids[n.ID] || !validText(n.Label, 200, false) ||
			!validText(n.Detail, 2048, true) || !validPoint(n.X, n.Y) ||
			!(n.Width > 0 && n.Width <= 16384 && n.Height > 0 && n.Height <= 16384) {
			return errors.New("Nó do quadro inválido.")
		}
		switch n.Shape {
		case "step", "note", "topic", "decision", "text", "ellipse", "diamond", "rectangle":
		default:
			return errors.New("Forma do nó inválida.")
		}
		ids[n.ID] = true
	}
	for _, e := range b.Edges {
		if !ids[e.From] || !ids[e.To] || !validText(e.Label, 200, true) ||
			len(e.Points) == 1 || len(e.Points) > 16 {
			return errors.New("Conexão do quadro inválida.")
		}
		for _, p := range e.Points {
			if !validPoint(p.X, p.Y) {
				return errors.New("Trajeto da conexão inválido.")
			}
		}
	}
	return nil
}

func validText(value string, limit int, optional bool) bool {
	return utf8.ValidString(value) && utf8.RuneCountInString(value) <= limit &&
		(optional || strings.TrimSpace(value) != "")
}

func validLink(value string) bool {
	link, err := url.Parse(value)
	return len(value) <= 2048 && err == nil && link.Hostname() != "" && link.User == nil &&
		(link.Scheme == "https" || link.Scheme == "http")
}

func validPoint(x, y float64) bool {
	return math.Abs(x) <= 1_000_000 && math.Abs(y) <= 1_000_000
}
