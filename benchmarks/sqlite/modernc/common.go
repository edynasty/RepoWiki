package main

import (
	"database/sql"
	"fmt"
	"os"
	"strings"
	"time"
)

func run(driver string) {
	path := os.TempDir() + "/rwexp-" + driver + ".db"
	os.Remove(path)
	os.Remove(path + "-wal")
	os.Remove(path + "-shm")
	db, err := sql.Open(driver, dsn(path))
	if err != nil {
		panic(err)
	}
	defer db.Close()
	var ver string
	db.QueryRow("select sqlite_version()").Scan(&ver)
	_, err = db.Exec(`CREATE VIRTUAL TABLE docs USING fts5(title, summary, body, tokenize='unicode61')`)
	fmt.Println(driver, "sqlite", ver, "fts5 err:", err)
	if err != nil {
		return
	}
	_, terr := db.Exec(`CREATE VIRTUAL TABLE tri USING fts5(body, tokenize='trigram')`)
	fmt.Println("trigram err:", terr)
	words := strings.Fields("storage snapshot freshness invalidation retrieval search knowledge entry module workflow agent skill hook commit branch worktree evidence source citation budget token request")
	start := time.Now()
	tx, _ := db.Begin()
	st, _ := tx.Prepare(`INSERT INTO docs(title, summary, body) VALUES (?, ?, ?)`)
	for i := 0; i < 5000; i++ {
		var b strings.Builder
		for j := 0; j < 400; j++ {
			b.WriteString(words[(i*7+j*13)%len(words)])
			b.WriteByte(' ')
		}
		st.Exec(fmt.Sprintf("Entry %d %s", i, words[i%len(words)]), "summary "+words[(i+3)%len(words)], b.String())
	}
	tx.Commit()
	fmt.Println("insert 5000 docs:", time.Since(start).Round(time.Millisecond))
	start = time.Now()
	n := 0
	for k := 0; k < 200; k++ {
		rows, err := db.Query(`SELECT rowid, bm25(docs, 10.0, 5.0, 1.0), snippet(docs, 2, '[', ']', '…', 8) FROM docs WHERE docs MATCH ? ORDER BY bm25(docs, 10.0, 5.0, 1.0) LIMIT 10`, words[k%len(words)]+" "+words[(k+5)%len(words)])
		if err != nil {
			panic(err)
		}
		for rows.Next() {
			n++
		}
		rows.Close()
	}
	fmt.Println("200 queries:", time.Since(start).Round(time.Millisecond), "rows", n)
}
