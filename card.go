package anki

import (
	"database/sql"
	"fmt"
)

type card struct {
	ord     int
	suspend bool
}

func (c card) writeToDB(tx *sql.Tx, timestamp int64, deckID int64, noteID int64, idGen *idGenerator, due int) error {
	queue := 0
	if c.suspend {
		queue = -1
	}
	_, err := tx.Exec(
		`INSERT INTO cards VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		idGen.next(), // id
		noteID,       // nid
		deckID,       // did
		c.ord,        // ord
		timestamp,    // mod
		-1,           // usn
		0,            // type
		queue,        // queue
		due,          // due
		0,            // ivl
		0,            // factor
		0,            // reps
		0,            // lapses
		0,            // left
		0,            // odue
		0,            // odid
		0,            // flags
		"",           // data
	)
	if err != nil {
		return fmt.Errorf("insert card: %w", err)
	}
	return nil
}
