package parser

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDropMultipleNamesEnd(t *testing.T) {
	for _, sql := range []string{
		"DROP TABLE t, u",
		"DROP TABLE IF EXISTS IF EMPTY db.t, u ON CLUSTER c SYNC",
		"DROP DATABASE IF EXISTS IF EMPTY d ON CLUSTER c SYNC",
	} {
		require.Equal(t, Pos(len(sql)), parseOneStmt(t, sql).End(), sql)
	}
}
