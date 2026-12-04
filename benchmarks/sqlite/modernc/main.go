package main

import _ "modernc.org/sqlite"

func dsn(p string) string {
	return "file:" + p + "?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)"
}
func main() { run("sqlite") }
