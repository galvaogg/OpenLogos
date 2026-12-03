package desktop

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strings"
	"time"

	"gioui.org/font"
	"gioui.org/io/clipboard"

	"github.com/openlogos-local/openlogos/internal/share"
	"github.com/openlogos-local/openlogos/internal/study"
)

type shareState struct {
	kind, id string
	stop     context.CancelFunc
	link     string
	err      string
	copied   bool
}

func (s *shareState) matches(kind, id string) bool {
	return s.kind == kind && s.id == id
}

type shareResult struct {
	link string
	err  error
}

func lessonShareSnapshot(l study.Lesson, notes map[int]string) share.Snapshot {
	lesson := &share.Lesson{Topic: l.Topic, Summary: l.Summary, Sources: slices.Clone(l.Sources)}
	for i, c := range l.Cards {
		card := share.Card{
			Title: c.Title, Body: c.Body, Question: c.Question, Options: slices.Clone(c.Options),
			Correct: c.Correct, Explanation: c.Explanation, Hint: c.Hint, Note: notes[i],
			Images: slices.Clone(c.QuestionImages),
		}
		if c.QuestionSource != nil {
			card.SourceTitle, card.SourceURL = c.QuestionSource.Title, c.QuestionSource.URL
		}
		lesson.Cards = append(lesson.Cards, card)
	}
	return share.Snapshot{Title: l.Title, Kind: "lesson", Lesson: lesson}
}

func boardShareSnapshot(b study.Board) share.Snapshot {
	board := &share.Board{}
	cards := measureBoardNodes(b.Nodes)
	rects := make([]boardRect, len(b.Nodes))
	for i, n := range b.Nodes {
		card := cards[i]
		rects[i] = card.rect(boardNodePosition(n))
		board.Nodes = append(board.Nodes, share.Node{
			ID: n.ID, Label: n.Label, Detail: n.Detail, Shape: n.Shape,
			X: n.X, Y: n.Y, Width: float64(card.width), Height: float64(card.height),
		})
	}
	links, _ := layoutBoardEdges(newBoardShaper(), b, rects)
	for i, e := range b.Edges {
		edge := share.Edge{From: e.From, To: e.To, Label: e.Label}
		for _, p := range links[i].points {
			edge.Points = append(edge.Points, share.Point{X: float64(p.X), Y: float64(p.Y)})
		}
		board.Edges = append(board.Edges, edge)
	}
	return share.Snapshot{Title: b.Title, Kind: "board", Board: board}
}

var shareLinkPath = regexp.MustCompile(`^/s/[A-Za-z0-9_-]{16,128}$`)

func publishShare(ctx context.Context, baseURL, token string, snapshot share.Snapshot) (string, error) {
	baseURL, token = strings.TrimSpace(baseURL), strings.TrimSpace(token)
	if baseURL == "" || token == "" {
		return "", errors.New("Configure OPENLOGOS_SHARE_URL e OPENLOGOS_SHARE_TOKEN para criar links.")
	}
	base, err := url.Parse(baseURL)
	if err != nil || base.Hostname() == "" || base.User != nil || base.RawQuery != "" || base.ForceQuery ||
		base.Fragment != "" || base.RawPath != "" || (base.Path != "" && base.Path != "/") {
		return "", errors.New("Use a origem do site em OPENLOGOS_SHARE_URL, sem caminho ou parâmetros.")
	}
	host := base.Hostname()
	loopback := strings.EqualFold(host, "localhost") || net.ParseIP(host).IsLoopback()
	if base.Scheme != "https" && (base.Scheme != "http" || !loopback) {
		return "", errors.New("Use HTTPS em OPENLOGOS_SHARE_URL. HTTP é permitido só para testes locais.")
	}

	if err := snapshot.Validate(); err != nil {
		return "", err
	}
	body, err := json.Marshal(snapshot)
	if err != nil {
		return "", errors.New("Não foi possível preparar o conteúdo para compartilhar.")
	}
	if len(body) > share.MaxSnapshotBytes {
		return "", errors.New("O conteúdo excede o limite do servidor de compartilhamento.")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base.ResolveReference(&url.URL{Path: "/api/shares"}).String(), bytes.NewReader(body))
	if err != nil {
		return "", errors.New("Confira a URL do servidor de compartilhamento.")
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	client := http.Client{CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	resp, err := client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		return "", errors.New("Não foi possível acessar o servidor. Confira a conexão e a URL.")
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusCreated:
	case http.StatusUnauthorized, http.StatusForbidden:
		return "", errors.New("O servidor recusou a publicação. Confira OPENLOGOS_SHARE_TOKEN.")
	case http.StatusRequestEntityTooLarge:
		return "", errors.New("O conteúdo excede o limite do servidor de compartilhamento.")
	case http.StatusBadRequest:
		return "", errors.New("O servidor recusou o conteúdo. Confira a versão do servidor de compartilhamento.")
	default:
		return "", fmt.Errorf("O servidor de compartilhamento respondeu com HTTP %d. Confira a URL e tente novamente.", resp.StatusCode)
	}
	const limit = 8 * 1024
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	var result struct {
		URL string `json:"url"`
	}
	if err != nil || len(data) > limit || json.Unmarshal(data, &result) != nil {
		return "", errors.New("O servidor não devolveu um link de compartilhamento válido.")
	}
	link, err := url.Parse(result.URL)
	if err != nil || link.Scheme != base.Scheme || !strings.EqualFold(link.Host, base.Host) || link.User != nil ||
		link.RawQuery != "" || link.ForceQuery || link.Fragment != "" || link.RawPath != "" || !shareLinkPath.MatchString(link.Path) {
		return "", errors.New("O servidor devolveu um link fora do site configurado ou inválido.")
	}
	return link.String(), nil
}

func (s *studio) shareButton(kind, id string) view {
	var open func()
	if s.sharing.stop == nil || s.sharing.matches(kind, id) {
		open = func() {
			if !s.sharing.matches(kind, id) {
				s.sharing = shareState{kind: kind, id: id}
			}
		}
	}
	return s.button("share-open:"+kind+":"+id, "Compartilhar", "", outlineButton, open)
}

func (s *studio) startShare(snapshot share.Snapshot) {
	ui := &s.sharing
	if ui.stop != nil {
		return
	}
	ctx, cancel := context.WithTimeout(s.ctx, 20*time.Second)
	ui.stop, ui.err = cancel, ""
	server, token := os.Getenv("OPENLOGOS_SHARE_URL"), os.Getenv("OPENLOGOS_SHARE_TOKEN")
	s.work.Add(1)
	go func() {
		defer s.work.Done()
		link, err := publishShare(ctx, server, token, snapshot)
		if err != nil && ctx.Err() != nil {
			err = ctx.Err()
		}
		s.send(result{share: &shareResult{link: link, err: err}})
	}()
}

func (s *studio) finishShare(res shareResult) {
	ui := &s.sharing
	ui.stop()
	ui.stop, ui.link = nil, res.link
	switch {
	case errors.Is(res.err, context.Canceled):
		ui.err = "Solicitação de compartilhamento cancelada."
	case errors.Is(res.err, context.DeadlineExceeded):
		ui.err = "O servidor demorou a responder. Tente novamente."
	case res.err != nil:
		ui.err = res.err.Error()
	}
}

func (s *studio) sharePanel(kind, id string, hasNotes bool, snapshot func(bool) share.Snapshot) view {
	return func(g ctx) dim {
		ui := &s.sharing
		if !ui.matches(kind, id) {
			return dim{}
		}
		close := s.button("share-close", "Fechar", "", quietButton, func() {
			if ui.stop == nil {
				s.sharing = shareState{}
			}
		})
		var items []view
		switch {
		case ui.stop != nil:
			items = append(items, func(g ctx) dim {
				return row(g, s.label("Criando link…", 14, muted, font.Normal), gap(6),
					s.button("share-cancel", "Cancelar", "", quietButton, ui.stop))
			})
		case ui.link != "":
			copyLabel := "Copiar link"
			if ui.copied {
				copyLabel = "Link copiado"
			}
			items = append(items, s.label(ui.link, 14, ink, font.Normal), gap(6), func(g ctx) dim {
				return row(g, s.button("share-copy", copyLabel, "", primaryButton, func() {
					g.Execute(clipboard.WriteCmd{Type: "application/text", Data: io.NopCloser(strings.NewReader(ui.link))})
					ui.copied = true
				}), gap(6), close)
			})
		default:
			items = append(items, s.label("Qualquer pessoa com o link poderá ver esta cópia.", 14, muted, font.Normal), gap(6))
			createLabel := "Criar link"
			if hasNotes {
				createLabel = "Criar sem notas"
			}
			items = append(items, func(g ctx) dim {
				buttons := []view{s.button("share-create", createLabel, "", primaryButton, func() { s.startShare(snapshot(false)) }), gap(6)}
				if hasNotes {
					buttons = append(buttons, s.button("share-with-notes", "Criar com notas", "", outlineButton, func() { s.startShare(snapshot(true)) }), gap(6))
				}
				return row(g, append(buttons, close)...)
			})
		}
		if ui.err != "" {
			items = append(items, gap(6), s.label(ui.err, 13, bad, font.Normal))
		}
		return box(g, panel, line, 9, wide(inset(10, func(g ctx) dim { return column(g, items...) })))
	}
}
