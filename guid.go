package anki

import (
	"crypto/sha256"
	"strings"
)

func stableID(name string) int64 {
	h := sha256.Sum256([]byte(name))
	id := int64(h[0])<<48 | int64(h[1])<<40 | int64(h[2])<<32 |
		int64(h[3])<<24 | int64(h[4])<<16 | int64(h[5])<<8 | int64(h[6])
	if id < 0 {
		id = -id
	}
	return id
}

// DeckIDFor derives a stable, positive int64 deck ID from a name via SHA-256.
// [NewDeck] calls this automatically; use it directly only when you need the
// raw ID value (e.g. for cross-referencing or debugging).
func DeckIDFor(name string) int64 { return stableID(name) }

// ModelIDFor derives a stable, positive int64 model ID from a name via SHA-256.
// [NewModel] calls this automatically; use it directly only when you need the
// raw ID value.
func ModelIDFor(name string) int64 { return stableID(name) }

var base91Table = []byte(
	"abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789!#$%&()*+,-./:;<=>?@[]^_`{|}~",
)

// GUIDFor generates a stable, Base91-encoded GUID from the given values using
// the same algorithm as genanki. Join multiple values to derive a GUID from
// note content, which lets Anki match and update existing notes on re-import
// rather than creating duplicates.
//
//	note.GUID = anki.GUIDFor(word, translation)
func GUIDFor(values ...string) string {
	h := sha256.New()
	h.Write([]byte(strings.Join(values, "__")))
	b := h.Sum(nil)[:8]

	var n uint64
	for _, byte_ := range b {
		n = (n << 8) | uint64(byte_)
	}

	base := uint64(len(base91Table))
	var rev []byte
	for n > 0 {
		rev = append(rev, base91Table[n%base])
		n /= base
	}
	for i, j := 0, len(rev)-1; i < j; i, j = i+1, j-1 {
		rev[i], rev[j] = rev[j], rev[i]
	}
	return string(rev)
}
