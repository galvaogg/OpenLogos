package desktop

import (
	"math"
	"path/filepath"
	"testing"

	"github.com/openlogos-local/openlogos/internal/study"
)

func TestBoardArrangementAndPersistence(t *testing.T) {
	old := study.ExampleBoard()
	old.Nodes[0].X, old.Nodes[0].Y = 40, 35
	proposed := old.Clone()
	proposed.Nodes = append(proposed.Nodes, study.BoardNode{ID: "limites", Label: "Limites", Shape: "note"})
	proposed.Edges = append(proposed.Edges, study.BoardEdge{From: "pergunta", To: "limites"})
	arrangeBoard(&proposed, &old)
	if err := study.ValidateBoard(proposed); err != nil {
		t.Fatal(err)
	}
	layouts := measureBoardNodes(proposed.Nodes)
	added := len(old.Nodes)
	for i, node := range old.Nodes {
		next := proposed.Nodes[i]
		if next.X != node.X || next.Y != node.Y {
			t.Fatalf("moved existing node %q", node.ID)
		}
		if layouts[added].rect(boardNodePosition(proposed.Nodes[added])).overlaps(layouts[i].rect(boardNodePosition(next))) {
			t.Fatalf("new node overlaps %q", node.ID)
		}
	}
	path := filepath.Join(t.TempDir(), "library.json")
	var lib study.Library
	id := lib.AddBoard(proposed)
	if err := study.SaveLibrary(path, lib); err != nil {
		t.Fatal(err)
	}
	got, err := study.LoadLibrary(path)
	if err != nil {
		t.Fatal(err)
	}
	b := got.Board(id)
	if b == nil || len(b.Nodes) != len(proposed.Nodes) || b.Nodes[0].X != 40 {
		t.Fatalf("board data did not survive reload: %+v", b)
	}
}

func TestBoardRejectsInvalidProviderGraphs(t *testing.T) {
	for name, corrupt := range map[string]func(*study.Board){
		"dangling edge":   func(b *study.Board) { b.Edges[0].To = "missing" },
		"duplicate node":  func(b *study.Board) { b.Nodes[1].ID = b.Nodes[0].ID },
		"unbounded point": func(b *study.Board) { b.Nodes[0].X = math.Inf(1) },
		"unknown shape":   func(b *study.Board) { b.Nodes[0].Shape = "external" },
	} {
		t.Run(name, func(t *testing.T) {
			b := study.ExampleBoard()
			corrupt(&b)
			if err := study.ValidateBoard(b); err == nil {
				t.Fatal("accepted invalid graph")
			}
		})
	}
}
