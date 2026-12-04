package main

import (
	_ "github.com/ncruces/go-sqlite3/driver"
	_ "github.com/ncruces/go-sqlite3/embed"
)

func dsn(p string) string {
	return "file:" + p + "?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)"
}
func main() { run("sqlite3") }
