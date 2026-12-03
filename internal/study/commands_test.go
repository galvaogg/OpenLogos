package study

import (
	"strings"
	"testing"
)

func TestParseStudyRequest(t *testing.T) {
	for _, tc := range []struct{ input, command, topic string }{
		{"  Movimentos da Lua  ", "/licao", "Movimentos da Lua"},
		{"/LICAO ciência", "/licao", "ciência"},
		{"/aprofundar   energia  solar", "/aprofundar", "energia  solar"},
		{"/praticar frações", "/praticar", "frações"},
		{"/revisar\tfísica", "/revisar", "física"},
		{"", "", ""}, {"/", "", ""}, {"/licao", "", ""}, {"/terminal calc", "", ""},
	} {
		request, err := ParseRequest(tc.input)
		if (err != nil) != (tc.command == "") || request.Command != tc.command || request.Topic != tc.topic {
			t.Errorf("%q: got %+v, %v", tc.input, request, err)
		}
	}
}

func TestVisualStudyCommands(t *testing.T) {
	for input, kind := range map[string]string{"/mapa": "mindmap", "/fluxo": "flowchart", "/linha-do-tempo": "timeline"} {
		request, err := ParseRequest(input + " ciclo da água")
		if err != nil || request.BoardKind != kind || request.Topic != "ciclo da água" {
			t.Fatalf("%s: %+v, %v", input, request, err)
		}
	}
}

func TestStudyQuestionRequests(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  bool
	}{
		{"/questoes frações", true},
		{"/QUESTÕES biologia", true},
		{"Busque questões sobre fotossíntese", true},
		{"Dê algumas questões sobre fotossíntese", true},
		{"Pesquise no Google questões de química", true},
		{"Pesquise no Google por 2 questões de química", true},
		{"2 questões de história do ENEM", true},
		{"/praticar encontre questões de matemática", true},
		{"/praticar fases da Lua", false},
		{"A questão agrária no Brasil", false},
		{"Questões ambientais no Brasil", false},
		{"Quero estudar questões ambientais", false},
		{"Crie questões sobre frações", false},
		{"/praticar frações sem buscar questões na web", false},
		{"Questões de probabilidade, não use o Google", false},
		{"Como questões abertas ajudam na aprendizagem?", false},
	} {
		request, err := ParseRequest(tc.input)
		if err != nil || request.searchesQuestions() != tc.want {
			t.Errorf("%q: got %v, %v", tc.input, request.searchesQuestions(), err)
		}
	}
}

func TestStudyGuidanceUsesRegisteredCommand(t *testing.T) {
	request := Request{Command: "/praticar", Topic: "Frações"}
	if guide := request.guidance(); !strings.HasPrefix(guide, Commands[2].guidance) || !strings.Contains(guide, "Dificuldade Intermediária") {
		t.Fatal("expected trusted practice guidance and default difficulty")
	}
	request.Difficulty = Advanced
	if guide := request.guidance(); !strings.Contains(guide, "Dificuldade Avançada") || !strings.Contains(guide, "dois ou mais conceitos") {
		t.Fatal("expected advanced exercises to combine concepts")
	}
	request.Command = "untrusted"
	if request.guidance() != Commands[0].guidance {
		t.Fatal("unknown command must not become provider instructions")
	}
}
