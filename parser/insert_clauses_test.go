package parser

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestInsertClausesEnd(t *testing.T) {
	for _, sql := range []string{
		"INSERT INTO t SETTINGS async_insert = 1 FORMAT JSONEachRow",
		"INSERT INTO t SETTINGS max_threads = 1 SELECT 1",
		"INSERT INTO t WITH 1 AS x SELECT x",
		"INSERT INTO t (SELECT 1) UNION ALL SELECT 2",
		"INSERT INTO FUNCTION file('x.csv') PARTITION BY a SELECT 1",
	} {
		require.Equal(t, Pos(len(sql)), parseOneStmt(t, sql).End(), sql)
	}
}
