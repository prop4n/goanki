package anki

// IDs match genanki for cross-library compatibility. The "(goanki)" suffix
// avoids clashes with Anki's own built-in note types on import.

const cardCSS = `.card {
 font-family: arial;
 font-size: 20px;
 text-align: center;
 color: black;
 background-color: white;
}
`

// BasicModel returns a new instance of the simple front/back note type.
func BasicModel() *Model {
	return &Model{
		ID:   1559383000,
		Name: "Basic (goanki)",
		Fields: []Field{
			{Name: "Front", Font: "Arial"},
			{Name: "Back", Font: "Arial"},
		},
		Templates: []Template{
			{
				Name: "Card 1",
				QFmt: "{{Front}}",
				AFmt: "{{FrontSide}}\n\n<hr id=answer>\n\n{{Back}}",
			},
		},
		CSS:       cardCSS,
		LatexPre:  defaultLatexPre,
		LatexPost: defaultLatexPost,
	}
}

// BasicAndReversedModel returns a new instance of the note type that generates
// both a front→back and a back→front card.
func BasicAndReversedModel() *Model {
	return &Model{
		ID:   1485830179,
		Name: "Basic (and reversed card) (goanki)",
		Fields: []Field{
			{Name: "Front", Font: "Arial"},
			{Name: "Back", Font: "Arial"},
		},
		Templates: []Template{
			{
				Name: "Card 1",
				QFmt: "{{Front}}",
				AFmt: "{{FrontSide}}\n\n<hr id=answer>\n\n{{Back}}",
			},
			{
				Name: "Card 2",
				QFmt: "{{Back}}",
				AFmt: "{{FrontSide}}\n\n<hr id=answer>\n\n{{Front}}",
			},
		},
		CSS:       cardCSS,
		LatexPre:  defaultLatexPre,
		LatexPost: defaultLatexPost,
	}
}

// BasicOptionalReversedModel returns a new instance of the note type that
// generates a reverse card only when the "Add Reverse" field is non-empty.
func BasicOptionalReversedModel() *Model {
	return &Model{
		ID:   1382232460,
		Name: "Basic (optional reversed card) (goanki)",
		Fields: []Field{
			{Name: "Front", Font: "Arial"},
			{Name: "Back", Font: "Arial"},
			{Name: "Add Reverse", Font: "Arial"},
		},
		Templates: []Template{
			{
				Name: "Card 1",
				QFmt: "{{Front}}",
				AFmt: "{{FrontSide}}\n\n<hr id=answer>\n\n{{Back}}",
			},
			{
				Name: "Card 2",
				QFmt: "{{#Add Reverse}}{{Back}}{{/Add Reverse}}",
				AFmt: "{{FrontSide}}\n\n<hr id=answer>\n\n{{Front}}",
			},
		},
		CSS:       cardCSS,
		LatexPre:  defaultLatexPre,
		LatexPost: defaultLatexPost,
	}
}

// BasicTypeAnswerModel returns a new instance of the note type that shows a
// text-input box on the question side.
func BasicTypeAnswerModel() *Model {
	return &Model{
		ID:   1305534440,
		Name: "Basic (type in the answer) (goanki)",
		Fields: []Field{
			{Name: "Front", Font: "Arial"},
			{Name: "Back", Font: "Arial"},
		},
		Templates: []Template{
			{
				Name: "Card 1",
				QFmt: "{{Front}}\n\n{{type:Back}}",
				AFmt: "{{Front}}\n\n<hr id=answer>\n\n{{type:Back}}",
			},
		},
		CSS:       cardCSS,
		LatexPre:  defaultLatexPre,
		LatexPost: defaultLatexPost,
	}
}

// ClozeModel returns a new instance of the cloze deletion note type.
// Use {{c1::text}} syntax in the "Text" field.
func ClozeModel() *Model {
	return &Model{
		ID:   1550428389,
		Name: "Cloze (goanki)",
		Type: ModelCloze,
		Fields: []Field{
			{Name: "Text", Font: "Arial"},
			{Name: "Back Extra", Font: "Arial"},
		},
		Templates: []Template{
			{
				Name: "Cloze",
				QFmt: "{{cloze:Text}}",
				AFmt: "{{cloze:Text}}<br>\n{{Back Extra}}",
			},
		},
		CSS: cardCSS + `
.cloze {
 font-weight: bold;
 color: blue;
}
.nightMode .cloze {
 color: lightblue;
}`,
		LatexPre:  defaultLatexPre,
		LatexPost: defaultLatexPost,
	}
}
