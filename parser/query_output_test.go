package parser

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestQueryOutputEnd(t *testing.T) {
	for _, sql := range []string{
		"SELECT 1 INTO OUTFILE 'x.csv' APPEND AND STDOUT",
		"SELECT 1 INTO OUTFILE 'x.csv' TRUNCATE",
		"SELECT 1 INTO OUTFILE 'x.csv' COMPRESSION 'gzip' LEVEL 3",
		"SELECT 1 FORMAT CSV SETTINGS a = 1",
		"(SELECT 1) INTO OUTFILE 'x.csv'",
		"(SELECT 1) FORMAT CSV SETTINGS a = 1",
	} {
		require.Equal(t, Pos(len(sql)), parseOneStmt(t, sql).End(), sql)
	}
}
