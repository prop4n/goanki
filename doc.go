// Package anki generates Anki flashcard packages (.apkg) from Go code.
//
// An .apkg file is a ZIP archive containing a SQLite database that Anki can
// import directly.
//
//	deck := anki.NewDeck("Go Flashcards")
//	deck.AddNote(anki.NewNote(anki.BasicModel(), "What does defer do?", "Delays execution until the surrounding function returns.").WithTags("go"))
//	if err := anki.NewPackage(deck).WriteToFile("go.apkg"); err != nil {
//	    log.Fatal(err)
//	}
package anki
