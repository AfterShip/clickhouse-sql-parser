package parser

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestShowStmtEnd(t *testing.T) {
	for _, sql := range []string{
		"SHOW PROCESSLIST",
		"SHOW FULL TEMPORARY TABLES",
		"SHOW CREATE DATABASE d",
		"SHOW CREATE TEMPORARY VIEW v",
		"SHOW CREATE t",
		"SHOW TABLES LIMIT 5",
		"SHOW COLUMNS FROM t FROM d",
		"SHOW INDEXES FROM t WHERE a = 1",
		"SHOW CLUSTER 'c'",
		"SHOW PROCESSLIST INTO OUTFILE 'f'",
	} {
		require.Equal(t, Pos(len(sql)), parseOneStmt(t, sql).End(), sql)
		require.Equal(t, Pos(len(sql)), parseOneStmt(t, sql+"  ;").End(), sql)
	}

	stmt, ok := parseOneStmt(t, "SHOW CREATE DATABASE d").(*ShowStmt)
	require.True(t, ok)
	require.Nil(t, stmt.Target)
	require.NotNil(t, stmt.Database)
	require.Equal(t, "d", stmt.Database.Name)
}
