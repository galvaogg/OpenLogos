package desktop

import (
	"image"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gioui.org/app"
	"gioui.org/f32"
	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"

	"github.com/openlogos-local/openlogos/internal/study"
)

func TestStudyWorkflowThroughGio(t *testing.T) {
	s := studio{
		window: new(app.Window), theme: studioTheme(), page: "home",
		path: filepath.Join(t.TempDir(), "library.json"), samples: study.SampleLessons(),
		lib:     study.Library{Provider: study.Codex, Feedback: study.FeedbackImmediate, Progress: make(map[string]*study.Progress)},
		results: make(chan result, 1), clicks: make(map[string]*studioButton),
		body: layout.List{Axis: layout.Vertical}, rail: layout.List{Axis: layout.Vertical},
		detail: layout.List{Axis: layout.Vertical},
	}
	s.editor.SingleLine, s.editor.Submit, s.editor.MaxLen = true, true, 240
	var router input.Router
	var ops op.Ops
	now := time.Now()
	frame := func() {
		now = now.Add(20 * time.Millisecond)
		ops.Reset()
		g := ctx{Now: now, Constraints: layout.Exact(image.Pt(1260, 810)), Ops: &ops, Source: router.Source()}
		s.tickReaderNote(g)
		s.collect()
		s.layout(g)
		router.Frame(&ops)
	}
	clickControl := func(label string, sidebar bool) {
		t.Helper()
		var labels []string
		for _, node := range router.AppendSemantics(nil) {
			if node.Desc.Label != "" {
				labels = append(labels, node.Desc.Label)
			}
			bounds := node.Desc.Bounds
			if !strings.HasPrefix(node.Desc.Label, label) || bounds.Empty() ||
				node.Desc.Gestures&input.ClickGesture == 0 || sidebar && bounds.Max.X > 224 {
				continue
			}
			center := f32.Pt(float32(bounds.Min.X+bounds.Dx()/2), float32(bounds.Min.Y+bounds.Dy()/2))
			router.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: center})
			frame()
			router.Queue(pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: center})
			frame()
			frame()
			return
		}
		t.Fatalf("missing control %q in %v", label, labels)
	}
	click := func(label string) { clickControl(label, false) }
	sidebarBounds := func(label string) []image.Rectangle {
		var matches []image.Rectangle
		for _, node := range router.AppendSemantics(nil) {
			bounds := node.Desc.Bounds
			if node.Desc.Label == label && !bounds.Empty() && bounds.Max.X <= 224 && node.Desc.Gestures&input.ClickGesture != 0 {
				matches = append(matches, bounds)
			}
		}
		return matches
	}
	editText := func(start, end int, text string) {
		router.Queue(key.EditEvent{Range: key.Range{Start: start, End: end}, Text: text})
		frame()
		frame()
	}

	frame()
	click("Pastas de estudo")
	click("Nova pasta")
	editText(0, 0, "Filosofia")
	click("Salvar pasta")
	if len(s.lib.Folders) != 1 || s.lib.Folders[0].Name != "Filosofia" {
		t.Fatalf("folder not saved: %+v", s.lib.Folders)
	}
	folder := s.lib.Folders[0].ID
	click("Novo estudo")
	click("Comandos de estudo")
	click("/praticar ·")
	editText(0, s.editor.Len(), "/pra")
	click("/praticar ·")
	editText(s.editor.Len(), s.editor.Len(), "identidade")
	draft := s.currentDraft()
	if draft.folder != folder || draft.prompt != "/praticar identidade" {
		t.Fatalf("wrong composer draft: %+v", draft)
	}

	s.stop = func() {}
	lesson := s.samples[0]
	lesson.Title = "Identidade para prova"
	s.results <- result{lesson: lesson, draft: draft}
	frame()
	frame()
	if s.page != "reader" || len(s.chat) != 1 {
		t.Fatal("generated lesson did not open")
	}
	if assigned := s.lib.FolderFor(s.lesson.ID); assigned == nil || assigned.ID != folder {
		t.Fatal("generated lesson did not open in the selected folder")
	}
	click("Chat de estudo")
	if got := sidebarBounds(lesson.Title); len(got) != 0 {
		t.Fatalf("folder lesson appeared outside its collapsed folder: %v", got)
	}
	clickControl("Filosofia", true)
	if s.page != "folders" || s.foldersUI.active != folder {
		t.Fatal("sidebar folder did not open its library page")
	}
	folderRows, nested := sidebarBounds("Filosofia"), sidebarBounds(lesson.Title)
	if len(folderRows) != 1 || len(nested) != 1 || nested[0].Min.X <= folderRows[0].Min.X {
		t.Fatalf("expected one indented lesson beneath the sidebar folder: %v %v", folderRows, nested)
	}
	clickControl(lesson.Title, true)
	if s.page != "reader" || s.lesson.Title != lesson.Title {
		t.Fatal("sidebar lesson did not open the reader")
	}
	click("Mover lição")
	click("Lições sem pasta")
	if s.page != "reader" || s.lib.FolderFor(s.lesson.ID) != nil {
		t.Fatal("moving the lesson did not return to the reader")
	}
	if loose := sidebarBounds(lesson.Title); len(loose) != 1 || loose[0].Min.X != folderRows[0].Min.X {
		t.Fatalf("expected one unfiled sidebar lesson after moving: %v", loose)
	}
	click("Escolha o critério")
	click("Ver dica")
	if !s.hintOpen || s.cardIndex != 3 {
		t.Fatal("exercise hint did not open")
	}
	click("A: ")
	if answer, ok := s.lib.ProgressFor(*s.lesson).Answers[3]; !ok || answer != 0 {
		t.Fatal("exercise did not record the answer")
	}
	click("Uma tábua por vez")
	click("Pensar além")
	if !s.hintOpen {
		t.Fatal("reflection did not open")
	}
	click("Escrever nota")
	const note = "Testar um exemplo de identidade."
	editText(0, 0, note)
	click("Minhas notas")

	saved, err := study.LoadLibrary(s.path)
	if err != nil || saved.Progress[s.lesson.ID].Notes[0] != note {
		t.Fatalf("note was not saved on navigation: %v", err)
	}
	click("Abrir nota de")
	if s.page != "reader" || !s.noteOpen || s.cardIndex != 0 {
		t.Fatal("notes index did not reopen the original card")
	}
	noteDir := t.TempDir()
	t.Setenv("OPENLOGOS_STUDIES_DIR", noteDir)
	click("Exportar PDF")
	noteFiles, err := os.ReadDir(noteDir)
	if err != nil || len(noteFiles) != 1 || filepath.Ext(noteFiles[0].Name()) != ".pdf" || s.notePDFError {
		t.Fatalf("note export through the reader: %v, %v, %s", noteFiles, err, s.notePDFStatus)
	}
	click("Aprofundar com IA")
	if s.page != "home" || !strings.HasPrefix(s.editor.Text(), "/aprofundar ") ||
		!strings.Contains(s.cardSource.text, note) {
		t.Fatal("follow-up did not attach the original study and note")
	}

	s.editor.SetText("/praticar @uma tabua")
	frame()
	click("Uma tábua por vez · Identidade para prova")
	click("Avançada")
	if draft := s.currentDraft(); draft.prompt != "/praticar Uma tábua por vez" ||
		!strings.Contains(draft.card.text, "Lição: Identidade para prova") ||
		strings.Contains(draft.card.text, note) || s.difficulty != study.Advanced {
		t.Fatalf("mention and difficulty did not resolve independently of private notes: %+v", draft)
	}

	t.Setenv("OPENLOGOS_STUDIES_DIR", t.TempDir())
	click("Comandos de estudo")
	click("/mapa ·")
	draft = s.currentDraft()
	s.stop = func() {}
	s.boardUI.running = true
	s.results <- result{board: study.ExampleBoard(), boardJob: &boardJob{origin: "home", chat: draft}}
	frame()
	frame()
	current := s.lib.Board(s.boardUI.id)
	if s.page != "board" || current == nil || s.currentDraft().prompt != "" {
		t.Fatal("the chat did not open its generated board")
	}

	proposed := current.Clone()
	proposed.Title = "Um quadro revisado"
	s.finishBoard(proposed, boardJob{target: current.ID}, nil)
	frame()
	if s.boardUI.preview == nil || current.Title == proposed.Title {
		t.Fatal("proposal overwrote the original before review")
	}
	click("Descartar")
	if s.boardUI.preview != nil || current.Title == proposed.Title {
		t.Fatal("discard changed the original")
	}
	s.finishBoard(proposed, boardJob{target: current.ID}, nil)
	frame()
	click("Aplicar proposta")
	if s.boardUI.preview != nil || current.Title != proposed.Title {
		t.Fatal("proposal was not applied")
	}
	click("Desfazer")
	if current.Title == proposed.Title {
		t.Fatal("undo did not restore the board")
	}
	click("Exportar")
	click("Excalidraw")
	if !strings.Contains(s.boardUI.message, ".excalidraw") || s.boardUI.err != "" {
		t.Fatalf("export did not finish: %q, %q", s.boardUI.message, s.boardUI.err)
	}
	click("Quadros visuais")
	click("Abrir quadro Como nasce")
	if s.page != "board" || s.boardUI.id != current.ID {
		t.Fatal("library did not reopen the saved board")
	}
	click("O navio de Teseu")
	click("Criar mapa")
	if s.page != "boards" || s.boardUI.kind != "mindmap" ||
		!strings.Contains(s.boardUI.source.text, "Uma tábua por vez") {
		t.Fatal("lesson did not become context for the visual agent")
	}
}
