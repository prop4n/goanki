# goanki

Go library for generating Anki flashcard decks (`.apkg`).

```sh
go get github.com/propan/goanki
```

Import the resulting file into Anki via File > Import.

## Basic usage

```go
deck := anki.NewDeck("Go Flashcards")

deck.
    AddNote(anki.NewNote(anki.BasicModel(), "What does defer do?", "Delays a function call until the surrounding function returns.").WithTags("go")).
    AddNote(anki.NewNote(anki.BasicModel(), "What is a goroutine?", "A lightweight thread managed by the Go runtime.").WithTags("go", "concurrency"))

if err := deck.WriteToFile("go.apkg"); err != nil {
    log.Fatal(err)
}
```

## Built-in note types

| Function | Cards per note |
|---|---|
| `BasicModel()` | 1 |
| `BasicAndReversedModel()` | 2 |
| `BasicOptionalReversedModel()` | 1 or 2 |
| `BasicTypeAnswerModel()` | 1 |
| `ClozeModel()` | 1 per deletion |

## Cloze

```go
deck.AddNote(anki.NewNote(anki.ClozeModel(),
    "In Go, {{c1::goroutines}} are scheduled by the {{c2::runtime}}.",
    "",
))
```

## Custom model

```go
model := anki.NewModel(
    9999999999,
    "Vocabulary",
    []anki.Field{
        {Name: "Word"},
        {Name: "Definition"},
        {Name: "Example"},
    },
    []anki.Template{
        {
            Name: "Recognition",
            QFmt: "{{Word}}",
            AFmt: "{{FrontSide}}<hr>{{Definition}}<br><em>{{Example}}</em>",
        },
        {
            Name: "Recall",
            QFmt: "{{Definition}}",
            AFmt: "{{FrontSide}}<hr>{{Word}}",
        },
    },
).WithCSS(".card { font-family: Arial; font-size: 20px; }")
```

Model IDs must be stable integers. Changing them causes Anki to treat the content as a new note type on the next import.

## Media files

Reference files in note fields with `[sound:hello.mp3]` or `<img src="diagram.png">`, then bundle them into the package:

```go
pkg := anki.NewPackage(deck)
pkg.AddMediaFiles("audio/hello.mp3", "img/diagram.png")

if err := pkg.WriteToFile("output.apkg"); err != nil {
    log.Fatal(err)
}
```

## Multiple decks

```go
pkg := anki.NewPackage(deckA, deckB, deckC)
if err := pkg.WriteToFile("output.apkg"); err != nil {
    log.Fatal(err)
}
```

## Stable GUIDs

By default a note's GUID is derived from its fields. Set it explicitly to keep a note stable across regenerations even if the field content changes:

```go
anki.NewNote(model, "front", "back").WithGUID("my-stable-id")
```

## Reproducible builds

```go
ts := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
if err := anki.NewPackage(deck).WriteToFileAt("output.apkg", ts); err != nil {
    log.Fatal(err)
}
```

## License

MIT
