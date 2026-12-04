package main

import _ "github.com/mattn/go-sqlite3"

func dsn(p string) string { return p + "?_journal_mode=WAL&_busy_timeout=5000" }
func main()               { run("sqlite3") }
