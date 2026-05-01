package anki

import (
	"database/sql"
	"encoding/json"
	"fmt"
)

// Deck groups notes under a named collection. Its ID is stable across
// regenerations and derived from the name via [DeckIDFor].
type Deck struct {
	ID          int64
	Name        string
	Description string
	notes       []*Note
	models      map[int64]*Model
	err         error // first error from AddNote, returned at write time
}

// NewDeck returns a deck whose ID is derived from name.
func NewDeck(name string) *Deck {
	return NewDeckWithID(DeckIDFor(name), name)
}

// NewDeckWithID creates a Deck with an explicit ID, for migrating existing decks.
func NewDeckWithID(id int64, name string) *Deck {
	return &Deck{
		ID:     id,
		Name:   name,
		models: make(map[int64]*Model),
	}
}

// AddNote appends a note to the deck and returns the deck for chaining.
// The first error is stored and returned when the package is written.
func (d *Deck) AddNote(n *Note) *Deck {
	if d.err != nil {
		return d
	}
	if n == nil {
		d.err = fmt.Errorf("note must not be nil")
		return d
	}
	if n.err != nil {
		d.err = n.err
		return d
	}
	if n.Model == nil {
		d.err = fmt.Errorf("note has no model")
		return d
	}
	d.notes = append(d.notes, n)
	d.models[n.Model.ID] = n.Model
	return d
}

// WriteToFile is shorthand for NewPackage(d).WriteToFile(path).
func (d *Deck) WriteToFile(path string) error {
	return NewPackage(d).WriteToFile(path)
}

type deckJSON struct {
	Collapsed bool   `json:"collapsed"`
	Conf      int    `json:"conf"`
	Desc      string `json:"desc"`
	Dyn       int    `json:"dyn"`
	ExtendNew int    `json:"extendNew"`
	ExtendRev int    `json:"extendRev"`
	ID        int64  `json:"id"`
	LrnToday  [2]int `json:"lrnToday"`
	Mod       int64  `json:"mod"`
	Name      string `json:"name"`
	NewToday  [2]int `json:"newToday"`
	RevToday  [2]int `json:"revToday"`
	TimeToday [2]int `json:"timeToday"`
	USN       int    `json:"usn"`
}

func (d *Deck) toJSON(mod int64) deckJSON {
	return deckJSON{
		Collapsed: false,
		Conf:      1,
		Desc:      d.Description,
		Dyn:       0,
		ExtendNew: 0,
		ExtendRev: 50,
		ID:        d.ID,
		LrnToday:  [2]int{163, 2},
		Mod:       mod,
		Name:      d.Name,
		NewToday:  [2]int{163, 2},
		RevToday:  [2]int{163, 0},
		TimeToday: [2]int{163, 23598},
		USN:       -1,
	}
}

func (d *Deck) writeToDB(tx *sql.Tx, timestamp int64, idGen *idGenerator) error {
	if d.err != nil {
		return d.err
	}
	if d.ID == 0 {
		return fmt.Errorf("deck ID must not be zero")
	}
	if d.Name == "" {
		return fmt.Errorf("deck Name must not be empty")
	}

	var decksRaw string
	if err := tx.QueryRow(`SELECT decks FROM col`).Scan(&decksRaw); err != nil {
		return fmt.Errorf("read col.decks: %w", err)
	}
	var decks map[string]any
	if err := json.Unmarshal([]byte(decksRaw), &decks); err != nil {
		return fmt.Errorf("parse col.decks: %w", err)
	}
	decks[fmt.Sprintf("%d", d.ID)] = d.toJSON(timestamp)
	decksJSON, err := json.Marshal(decks)
	if err != nil {
		return fmt.Errorf("marshal col.decks: %w", err)
	}
	if _, err := tx.Exec(`UPDATE col SET decks = ?`, string(decksJSON)); err != nil {
		return fmt.Errorf("update col.decks: %w", err)
	}

	var modelsRaw string
	if err := tx.QueryRow(`SELECT models FROM col`).Scan(&modelsRaw); err != nil {
		return fmt.Errorf("read col.models: %w", err)
	}
	var models map[string]any
	if err := json.Unmarshal([]byte(modelsRaw), &models); err != nil {
		return fmt.Errorf("parse col.models: %w", err)
	}
	for id, model := range d.models {
		mj, err := model.toJSON(timestamp, d.ID)
		if err != nil {
			return fmt.Errorf("model %d: %w", id, err)
		}
		models[fmt.Sprintf("%d", id)] = mj
	}
	modelsJSON, err := json.Marshal(models)
	if err != nil {
		return fmt.Errorf("marshal col.models: %w", err)
	}
	if _, err := tx.Exec(`UPDATE col SET models = ?`, string(modelsJSON)); err != nil {
		return fmt.Errorf("update col.models: %w", err)
	}

	for _, note := range d.notes {
		if err := note.writeToDB(tx, timestamp, d.ID, idGen); err != nil {
			return fmt.Errorf("write note: %w", err)
		}
	}
	return nil
}
