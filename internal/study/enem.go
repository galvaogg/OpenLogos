package study

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	ENEMCommand     = "/enem"
	enemAPI         = "https://api.enem.dev"
	enemPageSize    = 50
	enemBatchSize   = 5
	maxENEMBody     = 4096
	maxENEMQuestion = 2048
	maxENEMOption   = 1024
	maxENEMImages   = 12
)

var errENEMSyntax = errors.New("Use /enem 2023 matemática. Áreas: matemática, natureza, humanas, linguagens, inglês ou espanhol. Inclua o número para começar em outra questão.")

type ENEMRequest struct {
	year, start                 int
	discipline, language, label string
}

func ParseENEMRequest(topic string) (ENEMRequest, error) {
	fields := strings.Fields(strings.ToLower(topic))
	if len(fields) < 2 {
		return ENEMRequest{}, errENEMSyntax
	}
	year, err := strconv.Atoi(fields[0])
	if err != nil || len(fields[0]) != 4 || year < 2009 {
		return ENEMRequest{}, errENEMSyntax
	}
	request := ENEMRequest{year: year, start: 1}
	if len(fields) > 2 {
		if number, err := strconv.Atoi(fields[len(fields)-1]); err == nil {
			if number < 1 || number > 180 {
				return ENEMRequest{}, errors.New("O número da questão deve estar entre 1 e 180.")
			}
			request.start = number
			fields = fields[:len(fields)-1]
		}
	}
	switch strings.Join(fields[1:], " ") {
	case "matemática", "matematica":
		request.discipline, request.label = "matematica", "Matemática"
	case "natureza", "ciências da natureza", "ciencias da natureza":
		request.discipline, request.label = "ciencias-natureza", "Ciências da Natureza"
	case "humanas", "ciências humanas", "ciencias humanas":
		request.discipline, request.label = "ciencias-humanas", "Ciências Humanas"
	case "linguagens":
		request.discipline, request.label = "linguagens", "Linguagens"
	case "inglês", "ingles":
		request.discipline, request.language, request.label = "linguagens", "ingles", "Inglês"
	case "espanhol":
		request.discipline, request.language, request.label = "linguagens", "espanhol", "Espanhol"
	default:
		return ENEMRequest{}, errENEMSyntax
	}
	return request, nil
}

type enemQuestion struct {
	Index, Year                                                                 int
	Discipline, Language, Context, AlternativesIntroduction, CorrectAlternative string
	Files                                                                       []string
	Alternatives                                                                []struct {
		Letter, Text, File string
	}
}

type enemPage struct {
	Questions []enemQuestion
	Metadata  struct {
		HasMore bool
	}
}

func loadENEM(ctx context.Context, base string, request ENEMRequest) (Lesson, error) {
	title := fmt.Sprintf("ENEM %d · %s", request.year, request.label)
	lesson := Lesson{
		Title: title, Topic: request.label, ENEM: true,
		Sources: []string{"https://www.gov.br/inep/pt-br/areas-de-atuacao/avaliacao-e-exames-educacionais/enem/provas-e-gabaritos"},
		Cards:   []Card{{Title: "Prática com o caderno do ENEM", Body: "Responda às questões e confira o gabarito. Use os links de imagem para ver figuras do enunciado ou das alternativas."}},
	}
	seen := make(map[int]bool)
	path := fmt.Sprintf("/v1/exams/%d/questions", request.year)
	// The API uses question numbers as offsets and repeats the boundary question.
	firstOffset := (request.start - 1) / enemPageSize * enemPageSize
	for offset := firstOffset; offset < 180; offset += enemPageSize {
		if offset != firstOffset {
			if err := waitENEMPage(ctx); err != nil {
				return Lesson{}, err
			}
		}
		address := fmt.Sprintf("%s%s?limit=%d&offset=%d", base, path, enemPageSize, offset)
		if request.language != "" {
			address += "&language=" + request.language
		}
		page, err := fetchENEMPage(ctx, address, request)
		if err != nil {
			return Lesson{}, err
		}
		for _, q := range page.Questions {
			if q.Year != request.year || q.Index < request.start || q.Index > 180 || seen[q.Index] ||
				q.Discipline != request.discipline || q.Language != request.language {
				continue
			}
			card, ok := q.studyCard(path)
			if !ok {
				continue
			}
			seen[q.Index] = true
			lesson.Cards = append(lesson.Cards, card)
			if len(seen) == enemBatchSize {
				break
			}
		}
		if len(seen) == enemBatchSize || !page.Metadata.HasMore {
			break
		}
	}
	if len(seen) == 0 {
		return Lesson{}, errors.New("Nenhuma questão completa encontrada para essa edição, área e número inicial.")
	}
	lesson.Summary = fmt.Sprintf("Questões do ENEM %d em %s, a partir do número %d, com o gabarito da API ENEM.", request.year, request.label, request.start)
	return lesson, ValidateLesson(lesson)
}

func waitENEMPage(ctx context.Context) error {
	timer := time.NewTimer(time.Second)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func fetchENEMPage(ctx context.Context, address string, request ENEMRequest) (enemPage, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return enemPage{}, err
	}
	req.Header.Set("Accept", "application/json")
	response, err := http.DefaultClient.Do(req)
	if err != nil {
		return enemPage{}, fmt.Errorf("Falha ao conectar à API ENEM: %w", err)
	}
	defer response.Body.Close()
	switch response.StatusCode {
	case http.StatusOK:
	case http.StatusNotFound:
		return enemPage{}, fmt.Errorf("A edição ENEM %d não está disponível na API.", request.year)
	case http.StatusBadRequest:
		if request.language != "" {
			return enemPage{}, fmt.Errorf("A API ENEM não oferece %s na edição %d.", request.label, request.year)
		}
		return enemPage{}, errors.New("A API ENEM rejeitou a consulta.")
	case http.StatusTooManyRequests:
		return enemPage{}, errors.New("A API ENEM limitou as consultas. Aguarde alguns segundos e tente novamente.")
	default:
		return enemPage{}, fmt.Errorf("A API ENEM retornou HTTP %d. Tente novamente.", response.StatusCode)
	}
	var page enemPage
	if err := json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(&page); err != nil || page.Questions == nil {
		return enemPage{}, errors.New("A API ENEM devolveu uma lista de questões inválida.")
	}
	return page, nil
}

var enemMarkdownImage = regexp.MustCompile(`!\[[^\]\n]*\]\(([^)\s]+)\)`)
var enemImageURL = regexp.MustCompile(`^https://enem\.dev/\d{4}/questions/[a-z0-9-]+/[a-zA-Z0-9._-]+$`)

func (q enemQuestion) studyCard(path string) (Card, bool) {
	if len(q.Alternatives) != 5 || len(q.CorrectAlternative) != 1 ||
		q.CorrectAlternative[0] < 'A' || q.CorrectAlternative[0] > 'E' {
		return Card{}, false
	}
	title := fmt.Sprintf("Questão %d · ENEM %d", q.Index, q.Year)
	source := fmt.Sprintf("%s%s/%d", enemAPI, path, q.Index)
	if q.Language != "" {
		source += "?language=" + q.Language
	}
	card := Card{
		Title: title, Correct: int(q.CorrectAlternative[0] - 'A'), Options: make([]string, 5),
		Explanation:    "Gabarito do ENEM: alternativa " + q.CorrectAlternative + ".",
		QuestionOrigin: QuestionENEM, QuestionSource: &QuestionSource{Title: title + " · API ENEM", URL: source},
	}
	imageRef := func(address string) string {
		if !enemImageURL.MatchString(address) || !ValidQuestionURL(address) {
			return ""
		}
		index := slices.Index(card.QuestionImages, address)
		if index == -1 {
			index = len(card.QuestionImages)
			card.QuestionImages = append(card.QuestionImages, address)
		}
		return fmt.Sprintf("[Imagem %d]", index+1)
	}
	missingImage := false
	formatText := func(value string) string {
		return strings.TrimSpace(enemMarkdownImage.ReplaceAllStringFunc(value, func(image string) string {
			ref := imageRef(enemMarkdownImage.FindStringSubmatch(image)[1])
			missingImage = missingImage || ref == ""
			return ref
		}))
	}
	card.Body = formatText(q.Context)
	card.Question = formatText(q.AlternativesIntroduction)
	for _, address := range q.Files {
		missingImage = imageRef(address) == "" || missingImage
	}
	for _, choice := range q.Alternatives {
		if len(choice.Letter) != 1 || choice.Letter[0] < 'A' || choice.Letter[0] > 'E' {
			return Card{}, false
		}
		index := choice.Letter[0] - 'A'
		value := formatText(choice.Text)
		if choice.File != "" {
			ref := imageRef(choice.File)
			if ref == "" {
				return Card{}, false
			}
			if !strings.Contains(value, ref) {
				value = strings.TrimSpace(value + " " + ref)
			}
		}
		if card.Options[index] != "" || !ValidText(value, maxENEMOption) {
			return Card{}, false
		}
		card.Options[index] = value
	}
	return card, !missingImage && len(card.QuestionImages) <= maxENEMImages &&
		ValidText(card.Question, maxENEMQuestion) && utf8.RuneCountInString(card.Body) <= maxENEMBody
}

func (request ENEMRequest) Import(ctx context.Context) (Lesson, error) {
	return loadENEM(ctx, enemAPI, request)
}
