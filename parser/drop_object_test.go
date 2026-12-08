package parser

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDropObjectEnd(t *testing.T) {
	for _, sql := range []string{
		"DROP FUNCTION f",
		"DROP RESOURCE IF EXISTS r ON CLUSTER c",
	} {
		require.Equal(t, Pos(len(sql)), parseOneStmt(t, sql).End(), sql)
	}
}
