package study

import (
	"path/filepath"
	"testing"
)

func TestStudyFoldersPreserveProgress(t *testing.T) {
	path := filepath.Join(t.TempDir(), "library.json")
	lib, err := LoadLibrary(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(lib.Folders) != 0 {
		t.Fatalf("unexpected folders in empty library: %v", lib.Folders)
	}
	lesson := SampleLessons()[0]
	lib.ProgressFor(lesson).Visited[0] = true
	if err := lib.AddLesson(lesson); err != nil {
		t.Fatal(err)
	}
	generated := lib.Generated[0]
	lib.ProgressFor(generated).Cursor = 2
	first, err := lib.NameFolder("", "  Metafísica  ")
	if err != nil || lib.Folder(first).Name != "Metafísica" {
		t.Fatalf("create folder: %q, %v", first, err)
	}
	if _, err := lib.NameFolder("", "meTAfísiCA"); err == nil {
		t.Fatal("accepted duplicate name")
	}
	if _, err := lib.NameFolder("", "Nome\nCom quebra"); err == nil {
		t.Fatal("accepted line break in folder name")
	}
	second, err := lib.NameFolder("", "Lógica")
	if err != nil {
		t.Fatal(err)
	}
	for _, move := range []struct{ lesson, folder string }{
		{lesson.ID, first}, {generated.ID, first}, {generated.ID, second}, {generated.ID, second},
	} {
		if err := lib.MoveLesson(move.lesson, move.folder); err != nil {
			t.Fatal(err)
		}
	}
	if err := lib.MoveLesson(generated.ID, "missing"); err == nil {
		t.Fatal("accepted missing folder")
	}
	if renamed, err := lib.NameFolder(second, "Lógica clássica"); err != nil || renamed != second {
		t.Fatalf("rename changed identity: %q, %v", renamed, err)
	}
	if err := SaveLibrary(path, lib); err != nil {
		t.Fatal(err)
	}
	reopened, err := LoadLibrary(path)
	if err != nil {
		t.Fatal(err)
	}
	sampleFolder, generatedFolder := reopened.FolderFor(lesson.ID), reopened.FolderFor(generated.ID)
	if sampleFolder == nil || sampleFolder.ID != first || len(sampleFolder.Lessons) != 1 ||
		generatedFolder == nil || generatedFolder.ID != second || len(generatedFolder.Lessons) != 1 || generatedFolder.Name != "Lógica clássica" {
		t.Fatalf("folder restore lost assignments: %+v", reopened.Folders)
	}
	if !reopened.ProgressFor(lesson).Visited[0] || reopened.ProgressFor(generated).Cursor != 2 {
		t.Fatal("moving lesson changed its progress")
	}
	if err := reopened.MoveLesson(lesson.ID, ""); err != nil || reopened.FolderFor(lesson.ID) != nil {
		t.Fatalf("return lesson to unfiled: %v", err)
	}
}

func TestStudyFoldersRejectConflictingAssignments(t *testing.T) {
	var lib Library
	if err := lib.restoreFolders([]StudyFolder{
		{ID: "first", Name: "Metafísica", Lessons: []string{"sample-navio-de-teseu"}},
		{ID: "second", Name: "Lógica", Lessons: []string{"sample-navio-de-teseu"}},
	}); err == nil || len(lib.Folders) != 0 {
		t.Fatalf("restored conflicting assignments: %+v, %v", lib.Folders, err)
	}
}
