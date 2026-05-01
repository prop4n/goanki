package anki

import "encoding/json"

// Internal JSON types used only for marshaling into col.models.

type modelJSON struct {
	CSS       string         `json:"css"`
	DID       int64          `json:"did"`
	Fields    []fieldJSON    `json:"flds"`
	ID        string         `json:"id"`
	LatexPost string         `json:"latexPost"`
	LatexPre  string         `json:"latexPre"`
	LatexSVG  bool           `json:"latexsvg"`
	Mod       int64          `json:"mod"`
	Name      string         `json:"name"`
	Req       []reqEntry     `json:"req"`
	SortF     int            `json:"sortf"`
	Tags      []string       `json:"tags"`
	Templates []templateJSON `json:"tmpls"`
	Type      int            `json:"type"`
	USN       int            `json:"usn"`
	Vers      []any          `json:"vers"`
}

type fieldJSON struct {
	Name   string   `json:"name"`
	Font   string   `json:"font"`
	Size   int      `json:"size"`
	Sticky bool     `json:"sticky"`
	RTL    bool     `json:"rtl"`
	Media  []string `json:"media"`
	Ord    int      `json:"ord"`
}

type templateJSON struct {
	Name  string `json:"name"`
	QFmt  string `json:"qfmt"`
	AFmt  string `json:"afmt"`
	BQFmt string `json:"bqfmt"`
	BAFmt string `json:"bafmt"`
	BFont string `json:"bfont"`
	BSize int    `json:"bsize"`
	DID   *int64 `json:"did"` // always null — Anki uses the deck's own ID
	Ord   int    `json:"ord"`
}

type quantifier string

const (
	quantAll quantifier = "all"
	quantAny quantifier = "any"
)

type reqEntry struct {
	TemplateOrd int
	Quantifier  quantifier
	FieldOrds   []int
}

func (r reqEntry) MarshalJSON() ([]byte, error) {
	return json.Marshal([]any{r.TemplateOrd, r.Quantifier, r.FieldOrds})
}
