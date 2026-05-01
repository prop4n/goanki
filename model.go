package anki

import (
	"fmt"
	"strings"
	"sync"
)

// ModelType distinguishes note types.
type ModelType int

// Model type constants.
const (
	ModelFrontBack ModelType = 0 // one card per template
	ModelCloze     ModelType = 1 // one card per {{cN::}} deletion
)

const (
	defaultLatexPre = `\documentclass[12pt]{article}
\special{papersize=3in,5in}
\usepackage[utf8]{inputenc}
\usepackage{amssymb,amsmath}
\pagestyle{empty}
\setlength{\parindent}{0in}
\begin{document}
`
	defaultLatexPost = `\end{document}`
)

// Field defines a single input slot within a [Model].
type Field struct {
	Name   string
	Font   string // defaults to "Liberation Sans"
	Size   int    // point size; defaults to 20
	Sticky bool   // keep value between notes in the editor
	RTL    bool   // right-to-left text direction
	Media  []string
}

// Template defines how a card is rendered for a given [Model].
// QFmt and AFmt use Mustache syntax: {{FieldName}}, {{#Field}}…{{/Field}}.
type Template struct {
	Name  string
	QFmt  string // question (front) format
	AFmt  string // answer (back) format
	BQFmt string // browser question format (optional)
	BAFmt string // browser answer format (optional)
	BFont string // browser font override (optional)
	BSize int    // browser font size override (optional)
}

// Model is a note type that defines fields, card templates, and CSS.
// ID must be a stable integer — Anki uses it to match note types across imports.
// Do not modify Fields or Templates after the first note has been written;
// the required-fields descriptor is cached on first use.
type Model struct {
	ID             int64
	Name           string
	Fields         []Field
	Templates      []Template
	CSS            string
	Type           ModelType
	LatexPre       string
	LatexPost      string
	SortFieldIndex int

	reqOnce sync.Once
	reqVal  []reqEntry
	reqErr  error
}

// NewModel returns a Model whose ID is derived from name via SHA-256.
func NewModel(name string, fields []Field, templates []Template) *Model {
	return NewModelWithID(ModelIDFor(name), name, fields, templates)
}

// NewModelWithID creates a Model with an explicit ID, for migrating existing models.
func NewModelWithID(id int64, name string, fields []Field, templates []Template) *Model {
	return &Model{
		ID:        id,
		Name:      name,
		Fields:    fields,
		Templates: templates,
		LatexPre:  defaultLatexPre,
		LatexPost: defaultLatexPost,
	}
}

// WithCSS sets the card CSS and returns the model for chaining.
func (m *Model) WithCSS(css string) *Model {
	m.CSS = css
	return m
}

func (m *Model) req() ([]reqEntry, error) {
	m.reqOnce.Do(func() {
		m.reqVal, m.reqErr = m.computeReq()
	})
	return m.reqVal, m.reqErr
}

// computeReq mimics Anki's own logic: render each template with sentinel/empty
// values to determine which fields gate card creation.
func (m *Model) computeReq() ([]reqEntry, error) {
	fieldNames := make([]string, len(m.Fields))
	for i, f := range m.Fields {
		fieldNames[i] = f.Name
	}

	const sentinel = "SeNtInEl"
	var req []reqEntry

	for tmplOrd, tmpl := range m.Templates {
		var required []int

		// "all" pass: which fields, when absent, eliminate all content?
		for fieldOrd, name := range fieldNames {
			data := make(map[string]string, len(fieldNames))
			for _, n := range fieldNames {
				data[n] = sentinel
			}
			data[name] = ""
			if !strings.Contains(renderMustache(tmpl.QFmt, data), sentinel) {
				required = append(required, fieldOrd)
			}
		}
		if len(required) > 0 {
			req = append(req, reqEntry{tmplOrd, quantAll, required})
			continue
		}

		// "any" pass: which fields, when present, contribute content?
		for fieldOrd, name := range fieldNames {
			data := make(map[string]string, len(fieldNames))
			for _, n := range fieldNames {
				data[n] = ""
			}
			data[name] = sentinel
			if strings.Contains(renderMustache(tmpl.QFmt, data), sentinel) {
				required = append(required, fieldOrd)
			}
		}
		if len(required) == 0 {
			return nil, fmt.Errorf("model %q template %q: cannot compute required fields; check qfmt", m.Name, tmpl.Name)
		}
		req = append(req, reqEntry{tmplOrd, quantAny, required})
	}
	return req, nil
}

func (m *Model) toJSON(timestamp int64, deckID int64) (modelJSON, error) {
	req, err := m.req()
	if err != nil {
		return modelJSON{}, err
	}

	latexPre := m.LatexPre
	if latexPre == "" {
		latexPre = defaultLatexPre
	}
	latexPost := m.LatexPost
	if latexPost == "" {
		latexPost = defaultLatexPost
	}

	flds := make([]fieldJSON, len(m.Fields))
	for i, f := range m.Fields {
		font := f.Font
		if font == "" {
			font = "Liberation Sans"
		}
		size := f.Size
		if size == 0 {
			size = 20
		}
		media := f.Media
		if media == nil {
			media = []string{}
		}
		flds[i] = fieldJSON{
			Name:   f.Name,
			Font:   font,
			Size:   size,
			Sticky: f.Sticky,
			RTL:    f.RTL,
			Media:  media,
			Ord:    i,
		}
	}

	tmpls := make([]templateJSON, len(m.Templates))
	for i, t := range m.Templates {
		tmpls[i] = templateJSON{
			Name:  t.Name,
			QFmt:  t.QFmt,
			AFmt:  t.AFmt,
			BQFmt: t.BQFmt,
			BAFmt: t.BAFmt,
			BFont: t.BFont,
			BSize: t.BSize,
			DID:   nil,
			Ord:   i,
		}
	}

	return modelJSON{
		CSS:       m.CSS,
		DID:       deckID,
		Fields:    flds,
		ID:        fmt.Sprintf("%d", m.ID),
		LatexPost: latexPost,
		LatexPre:  latexPre,
		LatexSVG:  false,
		Mod:       timestamp,
		Name:      m.Name,
		Req:       req,
		SortF:     m.SortFieldIndex,
		Tags:      []string{},
		Templates: tmpls,
		Type:      int(m.Type),
		USN:       -1,
		Vers:      []any{},
	}, nil
}
