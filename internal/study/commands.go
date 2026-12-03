package study

import (
	"errors"
	"regexp"
	"strings"
)

type Command struct {
	Name, Description, guidance, boardKind string
}

var Commands = []Command{
	{"/licao", "Aprender um assunto do começo", "Organize a lição do básico ao aplicado. Explique os pré-requisitos essenciais.", ""},
	{"/aprofundar", "Explorar causas, limites e exemplos", "Vá além da introdução. Explore o porquê, compare ideias próximas, mostre um caso-limite e proponha exercícios de aplicação.", ""},
	{"/praticar", "Treinar com exercícios de aplicação", "Priorize problemas concretos e escolhas que exigem raciocínio. Use os cards de leitura como preparação curta com exemplos resolvidos e os exercícios para transferência.", ""},
	{"/revisar", "Recuperar os pontos centrais", "Faça uma revisão concisa dos conceitos centrais. Inclua erros comuns e perguntas de recuperação ativa, evitando simplesmente repetir as explicações.", ""},
	{Name: "/questoes", Description: "Buscar questões de estudo no Google", guidance: "Priorize os exercícios e prepare o aluno com exemplos curtos."},
	{Name: ENEMCommand, Description: "Importar questões do ENEM · ex.: /enem 2023 matemática"},
	{Name: "/mapa", Description: "Relacionar conceitos em um mapa mental", boardKind: "mindmap"},
	{Name: "/fluxo", Description: "Mostrar etapas e decisões", boardKind: "flowchart"},
	{Name: "/linha-do-tempo", Description: "Organizar eventos em sequência", boardKind: "timeline"},
}

type Request struct {
	Command, Topic, BoardKind string
	Difficulty                Difficulty
}

type Difficulty uint8

const (
	Intermediate Difficulty = iota
	Basic
	Advanced
)

var DifficultyOptions = [...]struct {
	Value       Difficulty
	Label, goal string
}{
	{Basic, "Básica", "Introduza os pré-requisitos, resolva um exemplo passo a passo e faça exercícios de uma etapa com apoio."},
	{Intermediate, "Intermediária", "Exija aplicação em situações novas, comparação de estratégias e problemas de mais de uma etapa."},
	{Advanced, "Avançada", "Combine dois ou mais conceitos em problemas com várias etapas. Peça que a pessoa escolha a estratégia, justifique a conclusão e examine um erro plausível ou caso-limite."},
}

func SupportsOptions(command string) bool {
	return command == "/aprofundar" || command == "/praticar"
}

func ParseRequest(draft string) (Request, error) {
	draft = strings.TrimSpace(draft)
	if !ValidText(draft, 240) {
		return Request{}, errors.New("Digite o assunto para criar uma lição.")
	}
	if !strings.HasPrefix(draft, "/") {
		return Request{Command: Commands[0].Name, Topic: draft}, nil
	}
	fields := strings.Fields(draft)
	for _, command := range Commands {
		if strings.EqualFold(fields[0], command.Name) || command.Name == "/questoes" && strings.EqualFold(fields[0], "/questões") {
			topic := strings.TrimSpace(draft[len(fields[0]):])
			if topic == "" {
				if command.Name == ENEMCommand {
					return Request{}, errENEMSyntax
				}
				return Request{}, errors.New("Digite um assunto depois de " + command.Name + ".")
			}
			return Request{Command: command.Name, Topic: topic, BoardKind: command.boardKind}, nil
		}
	}
	return Request{}, errors.New("Comando desconhecido. Clique em / para ver os disponíveis.")
}

var questionLookup = regexp.MustCompile(`(?i)(^|[\s,])(busque|buscar|pesquise|pesquisar|procure|procurar|encontre|encontrar|traga|mostre|mande|quero|preciso de|d[eê]|liste|use|me passe)\s+(?:(?:no google|na web)\s+)?(?:por\s+)?(?:(?:algumas?|\d+)\s+)?quest([õo]es|[ãa]o)([\s:.,?!]|$)`)
var questionList = regexp.MustCompile(`(?i)^(\d+\s+)?quest([õo]es|[ãa]o)\s+(de|do|da|sobre|para)\s`)
var skipQuestionLookup = regexp.MustCompile(`(?i)\b(?:sem\s+(?:buscar|pesquisar|usar\s+(?:o\s+)?google)|n[ãa]o\s+(?:busque|pesquise|procure|use\s+(?:o\s+)?google))\b`)

func (request Request) searchesQuestions() bool {
	return request.Command == "/questoes" || !skipQuestionLookup.MatchString(request.Topic) &&
		(questionList.MatchString(request.Topic) || questionLookup.MatchString(request.Topic))
}

func (request Request) guidance() string {
	for _, command := range Commands {
		if request.Command == command.Name && command.guidance != "" {
			if SupportsOptions(request.Command) {
				for _, option := range DifficultyOptions {
					if option.Value == request.Difficulty {
						return command.guidance + "\nDificuldade " + option.Label + ". " + option.goal
					}
				}
			}
			return command.guidance
		}
	}
	return Commands[0].guidance
}
