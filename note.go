package anki

import (
	"database/sql"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Note is a single flashcard entry. Fields must match [Model.Fields] in count
// and order. GUID is derived from Fields when empty; set it explicitly to keep
// a note stable across regenerations even if field content changes.
type Note struct {
	Model  *Model
	Fields []string
	Tags   []string
	GUID   string
	err    error
}

// NewNote constructs a Note and validates the field count against the model.
// Any mismatch is stored and surfaces as an error when the package is written.
func NewNote(model *Model, fields ...string) *Note {
	n := &Note{Model: model, Fields: fields}
	if model == nil {
		n.err = fmt.Errorf("note has no model")
	} else if len(fields) != len(model.Fields) {
		n.err = fmt.Errorf("model %q expects %d fields, got %d", model.Name, len(model.Fields), len(fields))
	}
	return n
}

// WithTags sets the note's tags and returns the note for chaining.
func (n *Note) WithTags(tags ...string) *Note {
	n.Tags = tags
	return n
}

// WithGUID sets an explicit GUID and returns the note for chaining.
func (n *Note) WithGUID(guid string) *Note {
	n.GUID = guid
	return n
}

var (
	clozeNumberRe = regexp.MustCompile(`\{\{c(\d+)::`)
	clozeFieldRe  = regexp.MustCompile(`\{\{[^}]*?cloze:([^}]+)\}\}`)
)

func (n *Note) guid() string {
	if n.GUID != "" {
		return n.GUID
	}
	return GUIDFor(n.Fields...)
}

func (n *Note) sortField() string {
	idx := n.Model.SortFieldIndex
	if idx >= 0 && idx < len(n.Fields) {
		return n.Fields[idx]
	}
	if len(n.Fields) > 0 {
		return n.Fields[0]
	}
	return ""
}

func (n *Note) validate() error {
	if n.Model == nil {
		return fmt.Errorf("note has no model")
	}
	if len(n.Model.Fields) != len(n.Fields) {
		return fmt.Errorf("model %q expects %d fields, note has %d",
			n.Model.Name, len(n.Model.Fields), len(n.Fields))
	}
	for _, tag := range n.Tags {
		if strings.Contains(tag, " ") {
			return fmt.Errorf("tag %q contains a space; use separate tags instead", tag)
		}
	}
	return nil
}

func (n *Note) cards() ([]card, error) {
	switch n.Model.Type {
	case ModelFrontBack:
		return n.frontBackCards()
	case ModelCloze:
		return n.clozeCards(), nil
	default:
		return nil, fmt.Errorf("unknown model type %d", n.Model.Type)
	}
}

func (n *Note) frontBackCards() ([]card, error) {
	req, err := n.Model.req()
	if err != nil {
		return nil, err
	}
	var cards []card
	for _, entry := range req {
		var ok bool
		switch entry.Quantifier {
		case quantAll:
			ok = true
			for _, ord := range entry.FieldOrds {
				if n.Fields[ord] == "" {
					ok = false
					break
				}
			}
		case quantAny:
			for _, ord := range entry.FieldOrds {
				if n.Fields[ord] != "" {
					ok = true
					break
				}
			}
		}
		if ok {
			cards = append(cards, card{ord: entry.TemplateOrd})
		}
	}
	return cards, nil
}

func (n *Note) clozeCards() []card {
	tmplQFmt := ""
	if len(n.Model.Templates) > 0 {
		tmplQFmt = n.Model.Templates[0].QFmt
	}

	ordSet := make(map[int]struct{})
	for _, m := range clozeFieldRe.FindAllStringSubmatch(tmplQFmt, -1) {
		fieldName := m[1]
		fieldIdx := -1
		for i, f := range n.Model.Fields {
			if f.Name == fieldName {
				fieldIdx = i
				break
			}
		}
		if fieldIdx < 0 || fieldIdx >= len(n.Fields) {
			continue
		}
		for _, cm := range clozeNumberRe.FindAllStringSubmatch(n.Fields[fieldIdx], -1) {
			num, err := strconv.Atoi(cm[1])
			if err != nil {
				continue
			}
			if num > 0 {
				ordSet[num-1] = struct{}{}
			}
		}
	}

	if len(ordSet) == 0 {
		return []card{{ord: 0}}
	}
	cards := make([]card, 0, len(ordSet))
	for ord := range ordSet {
		cards = append(cards, card{ord: ord})
	}
	sort.Slice(cards, func(i, j int) bool { return cards[i].ord < cards[j].ord })
	return cards
}

func (n *Note) writeToDB(tx *sql.Tx, timestamp int64, deckID int64, idGen *idGenerator) error {
	if err := n.validate(); err != nil {
		return err
	}

	noteID := idGen.next()
	_, err := tx.Exec(
		`INSERT INTO notes VALUES(?,?,?,?,?,?,?,?,?,?,?)`,
		noteID,
		n.guid(),
		n.Model.ID,
		timestamp,
		-1,
		" "+strings.Join(n.Tags, " ")+" ",
		strings.Join(n.Fields, "\x1f"),
		n.sortField(),
		0,
		0,
		"",
	)
	if err != nil {
		return fmt.Errorf("insert note: %w", err)
	}

	cards, err := n.cards()
	if err != nil {
		return err
	}
	for _, c := range cards {
		if err := c.writeToDB(tx, timestamp, deckID, noteID, idGen, 0); err != nil {
			return err
		}
	}
	return nil
}
