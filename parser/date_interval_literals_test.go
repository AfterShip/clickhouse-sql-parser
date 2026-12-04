package parser

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDateAndIntervalLiteralEnd(t *testing.T) {
	for _, sql := range []string{
		"SELECT DATE '2020-01-01'",
		"SELECT INTERVAL '1 day'",
		"SELECT INTERVAL '1' DAYS",
	} {
		require.Equal(t, Pos(len(sql)), parseOneStmt(t, sql).End(), sql)
	}
}
