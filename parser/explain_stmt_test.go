package parser

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestExplainStmtEnd(t *testing.T) {
	for _, sql := range []string{
		"EXPLAIN SELECT 1",
		"EXPLAIN PLAN header = 1 SELECT 1",
		"EXPLAIN CURRENT TRANSACTION",
		"EXPLAIN CURRENT TRANSACTION header = 1",
	} {
		require.Equal(t, Pos(len(sql)), parseOneStmt(t, sql).End(), sql)
	}
}
