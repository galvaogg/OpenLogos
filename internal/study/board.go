package study

import (
	"crypto/rand"
	"errors"
	"math"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	BoardMaxNodes = 24
	BoardMaxEdges = 42
)

type Board struct {
	ID    string      `json:"id,omitempty"`
	Title string      `json:"title"`
	Kind  string      `json:"kind"`
	Nodes []BoardNode `json:"nodes"`
	Edges []BoardEdge `json:"edges"`
}

type BoardNode struct {
	ID     string  `json:"id"`
	Label  string  `json:"label"`
	Detail string  `json:"detail"`
	Shape  string  `json:"shape"`
	X      float64 `json:"x,omitempty"`
	Y      float64 `json:"y,omitempty"`
}

type BoardEdge struct {
	From  string `json:"from"`
	To    string `json:"to"`
	Label string `json:"label"`
}

func BoardKindName(kind string) string {
	switch kind {
	case "mindmap":
		return "Mapa mental"
	case "flowchart":
		return "Fluxograma"
	case "timeline":
		return "Linha do tempo"
	}
	return ""
}

func boardText(value string, limit int, optional bool) bool {
	return (optional && value == "" || ValidText(value, limit)) &&
		utf8.ValidString(value) && strings.IndexFunc(value, unicode.IsControl) < 0
}

func ValidateBoard(b Board) error {
	if BoardKindName(b.Kind) == "" || !boardText(b.Title, 90, false) ||
		len(b.Nodes) > BoardMaxNodes || len(b.Edges) > BoardMaxEdges {
		return errors.New("O quadro precisa de título válido e pode ter até 24 nós e 42 conexões.")
	}
	nodes := make(map[string]bool, len(b.Nodes))
	for _, n := range b.Nodes {
		if len(n.ID) == 0 || len(n.ID) > 36 || strings.IndexFunc(n.ID, func(r rune) bool {
			return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-')
		}) >= 0 || nodes[n.ID] || !boardText(n.Label, 58, false) || !boardText(n.Detail, 100, true) ||
			!(math.Abs(n.X) <= 10000 && math.Abs(n.Y) <= 10000) {
			return errors.New("O quadro contém um nó inválido ou repetido.")
		}
		switch n.Shape {
		case "topic", "step", "note", "decision", "ellipse", "diamond", "text":
		default:
			return errors.New("O quadro contém um tipo de nó desconhecido.")
		}
		nodes[n.ID] = true
	}
	edges := make(map[[2]string]bool, len(b.Edges))
	for _, e := range b.Edges {
		pair := [2]string{e.From, e.To}
		if !nodes[e.From] || !nodes[e.To] || e.From == e.To || edges[pair] || !boardText(e.Label, 35, true) {
			return errors.New("O quadro contém uma conexão inválida ou repetida.")
		}
		edges[pair] = true
	}
	return nil
}

func ValidateGeneratedBoard(b Board) error {
	if len(b.Nodes) < 2 || len(b.Edges) < 1 {
		return errors.New("O quadro gerado precisa ter ao menos dois nós e uma conexão.")
	}
	return ValidateBoard(b)
}

func (b Board) Clone() Board {
	b.Nodes = slices.Clone(b.Nodes)
	b.Edges = slices.Clone(b.Edges)
	return b
}

func (l *Library) Board(id string) *Board {
	if i := slices.IndexFunc(l.Boards, func(b Board) bool { return b.ID == id }); i >= 0 {
		return &l.Boards[i]
	}
	return nil
}

func (l *Library) AddBoard(b Board) string {
	b.ID = "board-" + strings.ToLower(rand.Text())
	l.Boards = append([]Board{b}, l.Boards...)
	return b.ID
}

func ExampleBoard() Board {
	b := Board{
		Title: "Como nasce uma investigação",
		Kind:  "mindmap",
		Nodes: []BoardNode{
			{ID: "pergunta", Label: "Pergunta de pesquisa", Detail: "O que queremos explicar?", Shape: "topic"},
			{ID: "observacao", Label: "Observação", Detail: "Registre o que chamou sua atenção.", Shape: "note", X: -340, Y: -100},
			{ID: "hipotese", Label: "Hipótese", Detail: "Proponha uma explicação que possa ser testada.", Shape: "step", X: 340, Y: 25},
			{ID: "evidencia", Label: "Evidências", Detail: "Compare registros, exemplos e medições.", Shape: "note", Y: -192},
			{ID: "teste", Label: "Teste", Detail: "Mude uma variável de cada vez.", Shape: "step", X: 340, Y: 180},
			{ID: "revisao", Label: "Revisão", Detail: "Refaça a pergunta à luz do que descobriu.", Shape: "note", X: -340, Y: 105},
			{ID: "interpretacao", Label: "Interpretação", Detail: "Procure tendências e explicações alternativas.", Shape: "step", X: 340, Y: -192},
		},
		Edges: []BoardEdge{
			{From: "pergunta", To: "observacao", Label: "parte de"},
			{From: "pergunta", To: "hipotese", Label: "sugere"},
			{From: "pergunta", To: "evidencia", Label: "busca"},
			{From: "hipotese", To: "teste", Label: "orienta"},
			{From: "evidencia", To: "interpretacao", Label: "sustenta"},
			{From: "observacao", To: "revisao", Label: "refina"},
		},
	}
	return b
}
