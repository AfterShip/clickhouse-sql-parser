package parser

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestShowStmtEnd(t *testing.T) {
	for _, sql := range []string{
		"SHOW CREATE DATABASE d",
		"SHOW CREATE t",
		"SHOW TABLES LIMIT 5",
		"SHOW COLUMNS FROM t FROM d",
		"SHOW INDEXES FROM t WHERE a = 1",
		"SHOW CLUSTER 'c'",
	} {
		require.Equal(t, Pos(len(sql)), parseOneStmt(t, sql).End(), sql)
	}
}
