package parser

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A statement cut short at any word must be a parse error or a statement that can be measured and printed, never a panic.
func TestParser_TruncatedStatementsDoNotPanic(t *testing.T) {
	assertNoPanic := func(name, sql string) {
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("%s: %q panicked: %v", name, sql, r)
			}
		}()
		stmts, err := NewParser(sql).ParseStmts()
		if err != nil {
			return
		}
		for _, stmt := range stmts {
			_ = stmt.End()
			_ = Format(stmt)
		}
	}

	for _, dir := range []string{"./testdata/basic", "./testdata/ddl", "./testdata/dml"} {
		files, err := filepath.Glob(filepath.Join(dir, "*.sql"))
		if err != nil {
			t.Fatal(err)
		}
		for _, file := range files {
			content, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			for _, statement := range strings.Split(string(content), ";") {
				words := strings.Fields(statement)
				for n := 1; n <= len(words); n++ {
					assertNoPanic(filepath.Base(file), strings.Join(words[:n], " "))
				}
			}
		}
	}

	// Statements that no fixture contains.
	for _, sql := range []string{
		"OPTIMIZE TABLE t PARTITION ALL",
		"CHECK TABLE t PARTITION ALL",
		"ALTER TABLE t FREEZE PARTITION ALL",
		"ALTER TABLE t MATERIALIZE INDEX i IN PARTITION ALL",
	} {
		assertNoPanic("extra", sql)
	}
}
