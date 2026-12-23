package parser

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTruncateEnd(t *testing.T) {
	for _, sql := range []string{
		"TRUNCATE TABLE IF EXISTS t ON CLUSTER c SYNC",
		"TRUNCATE DATABASE d",
		"TRUNCATE ALL TABLES FROM d",
		"TRUNCATE ALL TABLES FROM d NOT LIKE 'a%'",
	} {
		require.Equal(t, Pos(len(sql)), parseOneStmt(t, sql).End(), sql)
	}
}
