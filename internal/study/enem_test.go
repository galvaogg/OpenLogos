package study

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const testENEMImage = "https://enem.dev/2023/questions/50/example.png"

func TestENEMImport(t *testing.T) {
	request, err := ParseRequest("/ENEM 2023 Ciências Humanas 50")
	if err != nil || request.Command != ENEMCommand {
		t.Fatalf("parseStudyRequest = %+v, %v", request, err)
	}
	query, err := ParseENEMRequest(request.Topic)
	if err != nil || query.discipline != "ciencias-humanas" || query.start != 50 {
		t.Fatalf("parseENEMRequest = %+v, %v", query, err)
	}
	for _, invalid := range []string{"2023", "2023 50", "2023 biologia", "2023 humanas 181"} {
		if _, err := ParseENEMRequest(invalid); err == nil {
			t.Errorf("accepted invalid query %q", invalid)
		}
	}
	var question enemQuestion
	err = json.Unmarshal([]byte(`{
		"index":50, "year":2023, "discipline":"ciencias-humanas",
		"context":"Veja a figura: ![](`+testENEMImage+`)", "files":["`+testENEMImage+`"],
		"alternativesIntroduction":"Observe o mapa.", "correctAlternative":"E",
		"alternatives":[{"letter":"E","text":null,"file":"`+testENEMImage+`"},{"letter":"A","text":"Norte"},
			{"letter":"B","text":"Oeste"},{"letter":"C","text":"Sul"},{"letter":"D","text":"Leste"}]
	}`), &question)
	if err != nil {
		t.Fatal(err)
	}
	incomplete := question
	incomplete.Index = 51
	incomplete.Alternatives = incomplete.Alternatives[:4]
	next := question
	next.Index = 52
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/exams/2023/questions" || r.URL.Query().Get("limit") != "50" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL)
		}
		var page enemPage
		switch r.URL.Query().Get("offset") {
		case "0":
			page.Questions, page.Metadata.HasMore = []enemQuestion{question}, true
		case "50":
			page.Questions = []enemQuestion{question, incomplete, next}
		default:
			t.Errorf("unexpected offset %q", r.URL.Query().Get("offset"))
			http.Error(w, "", http.StatusBadRequest)
			return
		}
		_ = json.NewEncoder(w).Encode(page)
	}))
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	lesson, err := loadENEM(ctx, server.URL, query)
	if err != nil {
		t.Fatal(err)
	}
	if !lesson.ENEM || len(lesson.Cards) != 3 || !strings.Contains(lesson.Cards[2].Title, "52") {
		t.Fatalf("incomplete question or pagination duplicate imported: %+v", lesson)
	}
	card := lesson.Cards[1]
	if card.Correct != 4 || card.Options[0] != "Norte" || card.Options[4] != "[Imagem 1]" || card.Body != "Veja a figura: [Imagem 1]" ||
		len(card.QuestionImages) != 1 || card.QuestionImages[0] != testENEMImage || card.QuestionSource.URL != enemAPI+"/v1/exams/2023/questions/50" {
		t.Fatalf("wrong exercise: %+v", card)
	}
	lib := Library{}
	if err := lib.AddLesson(lesson); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "library.json")
	if err := SaveLibrary(path, lib); err != nil {
		t.Fatal(err)
	}
	reloaded, err := LoadLibrary(path)
	if err != nil || len(reloaded.Generated) != 1 || reloaded.Generated[0].Cards[1].QuestionImages[0] != testENEMImage {
		t.Fatalf("could not reopen imported questions: %v", err)
	}
}

func TestENEMConnectionErrors(t *testing.T) {
	for _, tc := range []struct {
		status int
		want   string
	}{
		{http.StatusOK, "lista de questões inválida"},
		{http.StatusNotFound, "edição ENEM 2023"},
		{http.StatusTooManyRequests, "limitou as consultas"},
	} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "erro simulado", tc.status)
		}))
		_, err := loadENEM(context.Background(), server.URL, ENEMRequest{year: 2023, start: 1})
		server.Close()
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Fatalf("HTTP %d: %v", tc.status, err)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := loadENEM(ctx, enemAPI, ENEMRequest{year: 2023, start: 1}); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled request = %v", err)
	}
}

func TestENEMLive(t *testing.T) {
	if os.Getenv("OPENLOGOS_TEST_ENEM_LIVE") != "1" {
		t.Skip("set OPENLOGOS_TEST_ENEM_LIVE=1 to query the public API")
	}
	for _, tc := range []struct {
		query, source  string
		count, correct int
		image          bool
	}{
		{"2023 matemática 147", "/2023/questions/147", 5, 3, false},
		{"2023 linguagens 24", "/2023/questions/24", 5, 4, true},
		{"2023 inglês", "/2023/questions/1?language=ingles", 4, 1, true},
		{"2009 natureza", "/2009/questions/", 5, -1, false},
	} {
		t.Run(tc.query, func(t *testing.T) {
			query, err := ParseENEMRequest(tc.query)
			if err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			lesson, err := loadENEM(ctx, enemAPI, query)
			if err != nil {
				t.Fatal(err)
			}
			card := lesson.Cards[1]
			if len(lesson.Cards)-1 < tc.count || !strings.Contains(card.QuestionSource.URL, tc.source) ||
				tc.correct >= 0 && card.Correct != tc.correct || tc.image && len(card.QuestionImages) == 0 {
				t.Fatalf("unexpected batch size %d or first question: %+v", len(lesson.Cards)-1, card)
			}
			if tc.image {
				req, err := http.NewRequestWithContext(ctx, http.MethodGet, card.QuestionImages[0], nil)
				if err != nil {
					t.Fatal(err)
				}
				response, err := http.DefaultClient.Do(req)
				if err != nil {
					t.Fatal(err)
				}
				response.Body.Close()
				if response.StatusCode != http.StatusOK || !strings.HasPrefix(response.Header.Get("Content-Type"), "image/") {
					t.Fatalf("API image is not available: HTTP %d", response.StatusCode)
				}
			}
		})
	}
}
