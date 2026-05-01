package anki

import (
	"archive/zip"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite" // SQLite driver
)

// Package assembles one or more decks into an Anki-compatible .apkg file.
type Package struct {
	decks      []*Deck
	mediaFiles []string
}

// NewPackage returns a package containing the given decks.
func NewPackage(decks ...*Deck) *Package {
	return &Package{decks: decks}
}

// AddMediaFiles registers files to bundle into the package.
// Reference them in note fields as [sound:file.mp3] or <img src="file.jpg">.
func (p *Package) AddMediaFiles(paths ...string) {
	p.mediaFiles = append(p.mediaFiles, paths...)
}

// WriteToFile writes the .apkg archive to path.
func (p *Package) WriteToFile(path string) error {
	return p.WriteToFileAt(path, time.Now())
}

// WriteToFileAt writes to path with a fixed timestamp for reproducible builds.
func (p *Package) WriteToFileAt(path string, ts time.Time) error {
	dbFile, err := os.CreateTemp("", "goanki-*.anki2")
	if err != nil {
		return fmt.Errorf("create temp db: %w", err)
	}
	dbPath := dbFile.Name()
	dbFile.Close()          //nolint:errcheck
	defer os.Remove(dbPath) //nolint:errcheck

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return fmt.Errorf("open sqlite: %w", err)
	}
	defer db.Close() //nolint:errcheck

	timestamp := ts.Unix()
	idGen := newIDGenerator(ts.UnixMilli())

	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}

	if err := initSchema(tx); err != nil {
		tx.Rollback() //nolint:errcheck
		return err
	}
	for _, deck := range p.decks {
		if err := deck.writeToDB(tx, timestamp, idGen); err != nil {
			tx.Rollback() //nolint:errcheck
			return fmt.Errorf("deck %q: %w", deck.Name, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit: %w", err)
	}

	return p.writeZip(path, dbPath)
}

func (p *Package) writeZip(dest, dbPath string) (err error) {
	f, err := os.Create(dest)
	if err != nil {
		return fmt.Errorf("create apkg: %w", err)
	}
	defer func() {
		if cerr := f.Close(); cerr != nil && err == nil {
			err = fmt.Errorf("close apkg: %w", cerr)
		}
	}()

	zw := zip.NewWriter(f)
	defer func() {
		// zw.Close writes the central directory — failure corrupts the archive.
		if cerr := zw.Close(); cerr != nil && err == nil {
			err = fmt.Errorf("finalize zip: %w", cerr)
		}
	}()

	if err := addFileToZip(zw, dbPath, "collection.anki2"); err != nil {
		return err
	}

	// deduplicate, preserving insertion order
	seen := make(map[string]struct{})
	var unique []string
	for _, path := range p.mediaFiles {
		if _, ok := seen[path]; !ok {
			seen[path] = struct{}{}
			unique = append(unique, path)
		}
	}

	mediaMap := make(map[string]string, len(unique))
	for i, path := range unique {
		mediaMap[fmt.Sprintf("%d", i)] = filepath.Base(path)
	}
	mediaJSON, err := json.Marshal(mediaMap)
	if err != nil {
		return fmt.Errorf("marshal media: %w", err)
	}
	mw, err := zw.Create("media")
	if err != nil {
		return fmt.Errorf("create media entry: %w", err)
	}
	if _, err := mw.Write(mediaJSON); err != nil {
		return fmt.Errorf("write media: %w", err)
	}

	for i, path := range unique {
		if err := addFileToZip(zw, path, fmt.Sprintf("%d", i)); err != nil {
			return fmt.Errorf("add media %q: %w", path, err)
		}
	}
	return nil
}

func addFileToZip(zw *zip.Writer, srcPath, name string) error {
	src, err := os.Open(srcPath)
	if err != nil {
		return fmt.Errorf("open %q: %w", srcPath, err)
	}
	defer src.Close() //nolint:errcheck

	w, err := zw.Create(name)
	if err != nil {
		return fmt.Errorf("create zip entry %q: %w", name, err)
	}
	if _, err := io.Copy(w, src); err != nil {
		return fmt.Errorf("copy %q into zip: %w", srcPath, err)
	}
	return nil
}

type idGenerator struct {
	cur int64
}

func newIDGenerator(baseMillis int64) *idGenerator {
	return &idGenerator{cur: baseMillis}
}

func (g *idGenerator) next() int64 {
	id := g.cur
	g.cur++
	return id
}
