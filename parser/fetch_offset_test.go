package parser

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFetchIsNotReserved(t *testing.T) {
	for _, sql := range []string{
		"SELECT a, fetch",
		"SELECT a FROM t fetch ORDER BY a",
	} {
		parseOneStmt(t, sql)
	}
}

func TestLimitClauseFetchEnd(t *testing.T) {
	for _, sql := range []string{
		"SELECT a FROM t ORDER BY a FETCH FIRST 2 ROWS ONLY",
		"SELECT a FROM t ORDER BY a FETCH NEXT 1 ROW WITH TIES",
		"SELECT a FROM t ORDER BY a OFFSET 1 ROWS",
		"SELECT a FROM t ORDER BY a OFFSET 1 ROW FETCH FIRST 2 ROWS ONLY",
	} {
		require.Equal(t, Pos(len(sql)), parseOneStmt(t, sql).End(), sql)
	}
}
