package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/openlogos-local/openlogos/internal/share"
)

const testOrigin = "https://estudos.example"
const testToken = "test-publisher-token"

const lessonJSON = `{"kind":"lesson","title":"Estudo <rascunho>","lesson":{"topic":"Biologia","summary":"Resumo","cards":[{"title":"O coração","body":"Um **<conceito>** e **um exemplo**. **aberto","question":"Qual?","options":["Uma","Duas"],"correct":1,"explanation":"São **duas**.","note":"Nota voluntariamente enviada","sourceTitle":"Atlas","sourceURL":"https://referencia.example/a","images":["https://enem.dev/2023/questions/24/example.png"]}],"sources":["Fonte independente"]}}`

func request(handler http.Handler, method, path, token, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	r.Header.Set("Content-Type", "application/json; charset=utf-8")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	return w
}

func testServer(t *testing.T, dir string) http.Handler {
	t.Helper()
	handler, err := newShareServer(testOrigin+"/", testToken, dir)
	if err != nil {
		t.Fatal(err)
	}
	return handler
}

func publish(t *testing.T, handler http.Handler, body string) string {
	t.Helper()
	response := request(handler, http.MethodPost, "/api/shares", testToken, body)
	if response.Code != http.StatusCreated {
		t.Fatalf("publication returned %d: %s", response.Code, response.Body.String())
	}
	var result struct{ URL string }
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	address, err := url.Parse(result.URL)
	if err != nil || !strings.HasPrefix(result.URL, testOrigin+"/s/") || len(address.Path) != len("/s/")+32 {
		t.Fatalf("unexpected public URL: %q", result.URL)
	}
	return address.Path
}

func TestPublishedLessonPersistsAndRendersOnlySnapshot(t *testing.T) {
	dir := t.TempDir()
	handler := testServer(t, dir)
	path := publish(t, handler, lessonJSON)
	other := publish(t, handler, strings.ReplaceAll(lessonJSON, "Nota voluntariamente enviada", "Outra nota"))
	if path == other {
		t.Fatal("publication paths collided")
	}

	handler = testServer(t, dir)
	response := request(handler, http.MethodGet, path, "", "")
	if response.Code != http.StatusOK {
		t.Fatalf("reader returned %d: %s", response.Code, response.Body.String())
	}
	if response.Header().Get("Cache-Control") != "no-store" ||
		response.Header().Get("X-Robots-Tag") != "noindex, nofollow" ||
		response.Header().Get("Referrer-Policy") != "no-referrer" ||
		response.Header().Get("Content-Security-Policy") == "" {
		t.Fatalf("privacy headers absent: %v", response.Header())
	}
	actual := response.Body.String()
	for _, want := range []string{
		"Estudo &lt;rascunho&gt;", "<strong>&lt;conceito&gt;</strong>", "<strong>um exemplo</strong>", "**aberto",
		"Nota voluntariamente enviada", "Ver gabarito", "São <strong>duas</strong>.",
		"Fonte independente", `href="https://referencia.example/a"`,
		`href="https://enem.dev/2023/questions/24/example.png">Imagem 1</a>`,
	} {
		if !strings.Contains(actual, want) {
			t.Fatalf("viewer does not render %q", want)
		}
	}
	for _, forbidden := range []string{"<rascunho>", "<conceito>", "Outra nota", testToken} {
		if strings.Contains(actual, forbidden) {
			t.Fatalf("viewer included %q", forbidden)
		}
	}
}

func TestPublishValidatesAuthenticationAndInput(t *testing.T) {
	dir := t.TempDir()
	handler := testServer(t, dir)
	for _, tc := range []struct {
		name, key, body string
		want            int
	}{
		{"anonymous", "", lessonJSON, http.StatusUnauthorized},
		{"wrong token", "wrong-token", lessonJSON, http.StatusUnauthorized},
		{"unknown field", testToken, strings.Replace(lessonJSON, `{"kind"`, `{"progress":{},"kind"`, 1), http.StatusBadRequest},
		{"invalid exercise", testToken, strings.Replace(lessonJSON, `"correct":1`, `"correct":8`, 1), http.StatusBadRequest},
		{"trailing JSON", testToken, lessonJSON + "{}", http.StatusBadRequest},
		{"oversize", testToken, strings.Repeat(" ", share.MaxSnapshotBytes+1), http.StatusRequestEntityTooLarge},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := request(handler, http.MethodPost, "/api/shares", tc.key, tc.body)
			if r.Code != tc.want {
				t.Fatalf("got %d, want %d: %s", r.Code, tc.want, r.Body.String())
			}
		})
	}
	files, err := os.ReadDir(dir)
	if err != nil || len(files) != 0 {
		t.Fatalf("invalid publications created data: %v, %v", files, err)
	}
	if r := request(handler, http.MethodGet, "/api/shares", "", ""); r.Code != http.StatusMethodNotAllowed {
		t.Fatalf("unexpected list response: %d", r.Code)
	}
	if r := request(handler, http.MethodGet, "/s/"+strings.Repeat("a", 32), "", ""); r.Code != http.StatusNotFound {
		t.Fatalf("unexpected missing-link response: %d", r.Code)
	}
}

func TestPublishedBoardHasSafeDataAndInteractiveAssets(t *testing.T) {
	handler := testServer(t, t.TempDir())
	path := publish(t, handler, `{"kind":"board","title":"Rede","board":{"nodes":[{"id":"a","label":"Entrada <mapa>","shape":"ellipse","x":20,"y":-50,"width":240,"height":110},{"id":"b","label":"Saída","shape":"diamond","x":280,"y":30,"width":210,"height":110}],"edges":[{"from":"a","to":"b","label":"Conexão","points":[{"x":260,"y":20},{"x":300,"y":65}]}]}}`)
	response := request(handler, http.MethodGet, path, "", "")
	if response.Code != http.StatusOK {
		t.Fatalf("board returned %d: %s", response.Code, response.Body.String())
	}
	body := response.Body.String()
	_, after, found := strings.Cut(body, `id="board-data">`)
	raw, _, closed := strings.Cut(after, "</script>")
	var board share.Board
	if !found || !closed || json.Unmarshal([]byte(raw), &board) != nil || len(board.Nodes) != 2 ||
		len(board.Edges) != 1 || len(board.Edges[0].Points) != 2 || board.Nodes[0].Label != "Entrada <mapa>" ||
		strings.Contains(raw, "<mapa>") {
		t.Fatalf("board data was not serialized safely: %q", raw)
	}
	if !strings.Contains(body, `type="module" src="/openlogos/board.js"`) ||
		!strings.Contains(body, "Conteúdo do quadro") || strings.Contains(body, "Ver gabarito") {
		t.Fatal("board rendered the wrong content or omitted its controls")
	}
	asset := request(handler, http.MethodGet, "/openlogos/board.js", "", "")
	if asset.Code != http.StatusOK ||
		!strings.HasPrefix(asset.Header().Get("Content-Type"), "text/javascript") ||
		!strings.Contains(asset.Body.String(), "pointermove") {
		t.Fatalf("board script was not served: %d %s", asset.Code, asset.Header().Get("Content-Type"))
	}
}

func TestServerRequiresSingleHTTPSOrigin(t *testing.T) {
	dir := t.TempDir()
	for _, base := range []string{"https://example.test/path", "https://example.test?token=x", "http://example.test", "https://user@example.test"} {
		if _, err := newShareServer(base, testToken, dir); err == nil {
			t.Errorf("accepted invalid origin %q", base)
		}
	}
	if _, err := newShareServer("http://127.0.0.1:8080", testToken, dir); err != nil {
		t.Errorf("loopback test origin was rejected: %v", err)
	}
}
