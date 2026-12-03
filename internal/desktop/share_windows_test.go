package desktop

import (
	"context"
	"encoding/json"
	"image"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"gioui.org/app"
	"gioui.org/f32"
	"gioui.org/io/input"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"

	"github.com/openlogos-local/openlogos/internal/share"
	"github.com/openlogos-local/openlogos/internal/study"
)

const testSharePath = "/s/1234567890abcdef1234567890abcdef"

func TestShareBoardSnapshot(t *testing.T) {
	b := study.ExampleBoard()
	b.Nodes[0].X, b.Nodes[0].Y = -645, 361
	snapshot := boardShareSnapshot(b)
	if err := snapshot.Validate(); err != nil {
		t.Fatal(err)
	}
	if snapshot.Lesson != nil || snapshot.Title != b.Title || len(snapshot.Board.Nodes) != len(b.Nodes) || len(snapshot.Board.Edges) != len(b.Edges) {
		t.Fatalf("wrong snapshot: %+v", snapshot)
	}
	n := snapshot.Board.Nodes[0]
	if n.X != -645 || n.Y != 361 || n.Shape != b.Nodes[0].Shape || n.Height <= 0 || n.Width <= 0 {
		t.Fatalf("wrong geometry: %+v", n)
	}
	for _, e := range snapshot.Board.Edges {
		if len(e.Points) < 2 {
			t.Fatalf("no routed geometry: %+v", e)
		}
	}
}

func TestPublishShareRejectsUntrustedURLs(t *testing.T) {
	snapshot := lessonShareSnapshot(study.SampleLessons()[0], nil)
	for _, tc := range []struct {
		name, body, expected string
		status               int
	}{
		{"redirect", "", "HTTP 307", http.StatusTemporaryRedirect},
		{"outside site", `{"url":"https://another.example` + testSharePath + `"}`, "fora do site", http.StatusCreated},
		{"query", `{"url":"ORIGIN` + testSharePath + `?token=private"}`, "inválido", http.StatusCreated},
		{"path encoding", `{"url":"ORIGIN/%73/1234567890abcdef1234567890abcdef"}`, "inválido", http.StatusCreated},
		{"oversize", strings.Repeat(" ", 8193), "válido", http.StatusCreated},
		{"invalid auth", "secret in response", "OPENLOGOS_SHARE_TOKEN", http.StatusUnauthorized},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/api/shares" {
					t.Errorf("followed redirect to %s", r.URL.Path)
				}
				if tc.status == http.StatusTemporaryRedirect {
					w.Header().Set("Location", "/redirected")
				}
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(strings.ReplaceAll(tc.body, "ORIGIN", "http://"+r.Host)))
			}))
			defer server.Close()
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			got, err := publishShare(ctx, server.URL, "secret", snapshot)
			if got != "" || err == nil || !strings.Contains(err.Error(), tc.expected) || strings.Contains(err.Error(), "secret") {
				t.Fatalf("got link=%q err=%v", got, err)
			}
		})
	}
	if _, err := publishShare(context.Background(), "http://example.com", "secret", snapshot); err == nil || !strings.Contains(err.Error(), "HTTPS") {
		t.Fatalf("expected insecure URL to be rejected, got %v", err)
	}
}

func TestShareLessonRequiresOptInThroughGio(t *testing.T) {
	snapshots := make(chan share.Snapshot, 2)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/shares" || r.Method != http.MethodPost || r.Header.Get("Authorization") != "Bearer test-token" {
			t.Error("incorrect publish request")
		}
		var snap share.Snapshot
		if err := json.NewDecoder(r.Body).Decode(&snap); err != nil {
			t.Errorf("invalid publish payload: %v", err)
		}
		snapshots <- snap
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]string{"url": "http://" + r.Host + testSharePath})
	}))
	defer server.Close()
	endpoint := server.URL
	t.Setenv("OPENLOGOS_SHARE_URL", endpoint)
	t.Setenv("OPENLOGOS_SHARE_TOKEN", "test-token")

	lesson := study.SampleLessons()[0]
	s := studio{
		window: new(app.Window), theme: studioTheme(), page: "reader", lesson: &lesson,
		lib: study.Library{Provider: study.Codex, Feedback: study.FeedbackImmediate, Progress: make(map[string]*study.Progress)},
		ctx: context.Background(), results: make(chan result, 1), clicks: make(map[string]*studioButton),
		body: layout.List{Axis: layout.Vertical}, rail: layout.List{Axis: layout.Vertical}, detail: layout.List{Axis: layout.Vertical},
	}
	progress := s.lib.ProgressFor(lesson)
	progress.Answers[3] = 2
	progress.Notes = map[int]string{0: "nota da aula"}
	var router input.Router
	var ops op.Ops
	now := time.Now()
	frame := func() {
		now = now.Add(20 * time.Millisecond)
		ops.Reset()
		g := ctx{Now: now, Constraints: layout.Exact(image.Pt(750, 580)), Ops: &ops, Source: router.Source()}
		s.collect()
		s.layout(g)
		router.Frame(&ops)
	}
	click := func(label string) {
		t.Helper()
		var labels []string
		for _, node := range router.AppendSemantics(nil) {
			labels = append(labels, node.Desc.Label)
			b := node.Desc.Bounds
			if node.Desc.Label != label || b.Empty() || node.Desc.Gestures&input.ClickGesture == 0 {
				continue
			}
			center := f32.Pt(float32((b.Min.X+b.Max.X)/2), float32((b.Min.Y+b.Max.Y)/2))
			router.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: center})
			frame()
			router.Queue(pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: center})
			frame()
			frame()
			return
		}
		t.Fatalf("missing %q in %v", label, labels)
	}
	for _, option := range []struct {
		button, note string
	}{{"Criar sem notas", ""}, {"Criar com notas", "nota da aula"}} {
		frame()
		click("Compartilhar")
		if len(snapshots) != 0 {
			t.Fatal("opening the sharing panel attempted to publish")
		}
		click(option.button)
		s.work.Wait()
		frame()
		if s.sharing.link != endpoint+testSharePath {
			t.Fatalf("missing link: %+v", s.sharing)
		}
		snap := <-snapshots
		if snap.Kind != "lesson" || snap.Title != lesson.Title || snap.Lesson.Cards[0].Note != option.note || snap.Board != nil {
			t.Fatalf("incorrect snapshot: %+v", snap)
		}
		if snap.Lesson.Cards[3].Correct != lesson.Cards[3].Correct || !slices.Equal(snap.Lesson.Cards[3].Options, lesson.Cards[3].Options) {
			t.Fatalf("exercise answer was replaced with personal progress: %+v", snap.Lesson.Cards[3])
		}
		click("Copiar link")
		if !s.sharing.copied {
			t.Fatal("copy action did not update the interface")
		}
		click("Fechar")
	}
}
