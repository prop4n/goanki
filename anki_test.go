package anki_test

import (
	"archive/zip"
	"database/sql"
	"io"
	"os"
	"testing"
	"time"

	_ "modernc.org/sqlite"

	anki "github.com/propan/goanki"
)

func TestGUIDFor(t *testing.T) {
	got := anki.GUIDFor("hello", "world")
	if got == "" {
		t.Fatal("GUIDFor returned empty string")
	}
	if got2 := anki.GUIDFor("hello", "world"); got != got2 {
		t.Fatalf("GUIDFor not stable: %q != %q", got, got2)
	}
	if other := anki.GUIDFor("hello"); other == got {
		t.Fatal("GUIDFor collision on different inputs")
	}
}

func TestBasicDeck(t *testing.T) {
	deck := anki.NewDeck("Test Deck")
	deck.AddNote(&anki.Note{
		Model:  anki.BasicModel(),
		Fields: []string{"What is Go?", "A compiled, statically typed language."},
		Tags:   []string{"programming", "golang"},
	})

	path := t.TempDir() + "/test.apkg"
	ts := time.Unix(1700000000, 0)
	if err := anki.NewPackage(deck).WriteToFileAt(path, ts); err != nil {
		t.Fatalf("WriteToFileAt: %v", err)
	}

	assertAPKG(t, path, 1, 1)
}

func TestReversedCards(t *testing.T) {
	deck := anki.NewDeck("Reversed Deck")
	deck.AddNote(&anki.Note{
		Model:  anki.BasicAndReversedModel(),
		Fields: []string{"Front", "Back"},
	})

	path := t.TempDir() + "/reversed.apkg"
	if err := deck.WriteToFile(path); err != nil {
		t.Fatalf("WriteToFile: %v", err)
	}

	assertAPKG(t, path, 1, 2)
}

func TestOptionalReversed_NoReverse(t *testing.T) {
	deck := anki.NewDeck("Optional Rev")
	deck.AddNote(&anki.Note{
		Model:  anki.BasicOptionalReversedModel(),
		Fields: []string{"Front", "Back", ""},
	})

	path := t.TempDir() + "/optrev.apkg"
	if err := anki.NewPackage(deck).WriteToFile(path); err != nil {
		t.Fatalf("WriteToFile: %v", err)
	}

	assertAPKG(t, path, 1, 1)
}

func TestOptionalReversed_WithReverse(t *testing.T) {
	deck := anki.NewDeck("Optional Rev With")
	deck.AddNote(&anki.Note{
		Model:  anki.BasicOptionalReversedModel(),
		Fields: []string{"Front", "Back", "y"},
	})

	path := t.TempDir() + "/optrev2.apkg"
	if err := anki.NewPackage(deck).WriteToFile(path); err != nil {
		t.Fatalf("WriteToFile: %v", err)
	}

	assertAPKG(t, path, 1, 2)
}

func TestClozeModel(t *testing.T) {
	deck := anki.NewDeck("Cloze Deck")
	deck.AddNote(&anki.Note{
		Model:  anki.ClozeModel(),
		Fields: []string{"The capital of France is {{c1::Paris}}.", ""},
	})

	path := t.TempDir() + "/cloze.apkg"
	if err := anki.NewPackage(deck).WriteToFile(path); err != nil {
		t.Fatalf("WriteToFile: %v", err)
	}

	assertAPKG(t, path, 1, 1)
}

func TestClozeMultiple(t *testing.T) {
	deck := anki.NewDeck("Cloze Multi")
	deck.AddNote(&anki.Note{
		Model:  anki.ClozeModel(),
		Fields: []string{"{{c1::Go}} was created by {{c2::Google}}.", ""},
	})

	path := t.TempDir() + "/cloze2.apkg"
	if err := anki.NewPackage(deck).WriteToFile(path); err != nil {
		t.Fatalf("WriteToFile: %v", err)
	}

	assertAPKG(t, path, 1, 2)
}

func TestMultipleDecks(t *testing.T) {
	deck1 := anki.NewDeck("Deck One")
	deck1.AddNote(&anki.Note{Model: anki.BasicModel(), Fields: []string{"A", "B"}})

	deck2 := anki.NewDeck("Deck Two")
	deck2.
		AddNote(&anki.Note{Model: anki.BasicModel(), Fields: []string{"C", "D"}}).
		AddNote(&anki.Note{Model: anki.BasicModel(), Fields: []string{"E", "F"}})

	path := t.TempDir() + "/multi.apkg"
	if err := anki.NewPackage(deck1, deck2).WriteToFile(path); err != nil {
		t.Fatalf("WriteToFile: %v", err)
	}

	assertAPKG(t, path, 3, 3)
}

func TestMediaFiles(t *testing.T) {
	mp3 := t.TempDir() + "/beep.mp3"
	os.WriteFile(mp3, []byte("fake audio"), 0o644) //nolint:errcheck

	deck := anki.NewDeck("Media Deck")
	deck.AddNote(&anki.Note{
		Model:  anki.BasicModel(),
		Fields: []string{"[sound:beep.mp3]", "Answer"},
	})

	pkg := anki.NewPackage(deck)
	pkg.AddMediaFiles(mp3)

	path := t.TempDir() + "/media.apkg"
	if err := pkg.WriteToFile(path); err != nil {
		t.Fatalf("WriteToFile: %v", err)
	}

	zr, err := zip.OpenReader(path)
	if err != nil {
		t.Fatalf("open zip: %v", err)
	}
	defer zr.Close() //nolint:errcheck

	var hasMedia, hasMediaFile bool
	for _, f := range zr.File {
		if f.Name == "media" {
			hasMedia = true
		}
		if f.Name == "0" {
			hasMediaFile = true
		}
	}
	if !hasMedia {
		t.Error("zip missing 'media' entry")
	}
	if !hasMediaFile {
		t.Error("zip missing media file entry '0'")
	}
}

func TestCustomGUID(t *testing.T) {
	deck := anki.NewDeck("GUID Deck")
	deck.AddNote(&anki.Note{
		Model:  anki.BasicModel(),
		Fields: []string{"Q", "A"},
		GUID:   "my-stable-guid",
	})

	path := t.TempDir() + "/guid.apkg"
	if err := anki.NewPackage(deck).WriteToFile(path); err != nil {
		t.Fatalf("WriteToFile: %v", err)
	}

	db := openApkgDB(t, path)
	defer db.Close() //nolint:errcheck

	var guid string
	db.QueryRow(`SELECT guid FROM notes`).Scan(&guid) //nolint:errcheck
	if guid != "my-stable-guid" {
		t.Fatalf("expected GUID %q, got %q", "my-stable-guid", guid)
	}
}

func TestTagSpaceValidation(t *testing.T) {
	deck := anki.NewDeck("Tag Deck")
	deck.AddNote(&anki.Note{
		Model:  anki.BasicModel(),
		Fields: []string{"Q", "A"},
		Tags:   []string{"invalid tag"},
	})

	path := t.TempDir() + "/tags.apkg"
	if err := anki.NewPackage(deck).WriteToFile(path); err == nil {
		t.Fatal("expected error for tag with space, got nil")
	}
}

func TestCustomModel(t *testing.T) {
	model := anki.NewModel(
		"My Custom Model",
		[]anki.Field{
			{Name: "Word"},
			{Name: "Definition"},
			{Name: "Example"},
		},
		[]anki.Template{
			{
				Name: "Recognition",
				QFmt: "{{Word}}",
				AFmt: "{{FrontSide}}<hr>{{Definition}}<br>{{Example}}",
			},
			{
				Name: "Recall",
				QFmt: "{{Definition}}",
				AFmt: "{{FrontSide}}<hr>{{Word}}",
			},
		},
	)

	deck := anki.NewDeck("Custom Model Deck")
	deck.AddNote(&anki.Note{
		Model:  model,
		Fields: []string{"ephemeral", "lasting a very short time", "The joy was ephemeral."},
	})

	path := t.TempDir() + "/custom.apkg"
	if err := anki.NewPackage(deck).WriteToFile(path); err != nil {
		t.Fatalf("WriteToFile: %v", err)
	}

	assertAPKG(t, path, 1, 2)
}

func TestHermeticBuild(t *testing.T) {
	build := func() string {
		deck := anki.NewDeck("Hermetic")
		deck.AddNote(&anki.Note{Model: anki.BasicModel(), Fields: []string{"Q", "A"}, GUID: "fixed"})
		path := t.TempDir() + "/hermetic.apkg"
		ts := time.Unix(1700000000, 0)
		if err := anki.NewPackage(deck).WriteToFileAt(path, ts); err != nil {
			t.Fatalf("WriteToFileAt: %v", err)
		}
		data, _ := os.ReadFile(path)
		return string(data)
	}

	if first, second := build(), build(); first != second {
		t.Fatal("build is not hermetic: two identical runs produced different output")
	}
}

// --- helpers ---

func assertAPKG(t *testing.T, path string, wantNotes, wantCards int) {
	t.Helper()
	db := openApkgDB(t, path)
	defer db.Close() //nolint:errcheck

	var notes int
	db.QueryRow(`SELECT COUNT(*) FROM notes`).Scan(&notes) //nolint:errcheck
	if notes != wantNotes {
		t.Errorf("notes: got %d, want %d", notes, wantNotes)
	}

	var cards int
	db.QueryRow(`SELECT COUNT(*) FROM cards`).Scan(&cards) //nolint:errcheck
	if cards != wantCards {
		t.Errorf("cards: got %d, want %d", cards, wantCards)
	}
}

func openApkgDB(t *testing.T, path string) *sql.DB {
	t.Helper()
	zr, err := zip.OpenReader(path)
	if err != nil {
		t.Fatalf("open zip %q: %v", path, err)
	}
	defer zr.Close() //nolint:errcheck

	for _, f := range zr.File {
		if f.Name != "collection.anki2" {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			t.Fatalf("open collection.anki2: %v", err)
		}
		defer rc.Close() //nolint:errcheck

		tmp, err := os.CreateTemp("", "test-*.anki2")
		if err != nil {
			t.Fatalf("create temp: %v", err)
		}
		t.Cleanup(func() { os.Remove(tmp.Name()) }) //nolint:errcheck

		if _, err := io.Copy(tmp, rc); err != nil {
			t.Fatalf("copy collection.anki2: %v", err)
		}
		tmp.Close() //nolint:errcheck

		db, err := sql.Open("sqlite", tmp.Name())
		if err != nil {
			t.Fatalf("open sqlite: %v", err)
		}
		return db
	}
	t.Fatalf("collection.anki2 not found in %q", path)
	return nil
}
