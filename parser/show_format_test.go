package parser

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// A format written as a bare name is formatted as one: ClickHouse rejects FORMAT 'TSV'.
func TestShowFormatKeepsBareName(t *testing.T) {
	for _, sql := range []string{
		"SHOW COLUMNS FROM t FORMAT TSV",
		"SHOW TABLES INTO OUTFILE 'f' FORMAT CSV",
		"SHOW DATABASES FORMAT JSON",
		"SHOW DATABASES FORMAT 'TabSeparated'",
	} {
		require.Equal(t, sql, Format(parseOneStmt(t, sql)), sql)
	}
}
