package parser

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSetOperationEnd(t *testing.T) {
	for _, sql := range []string{
		"SELECT 1 EXCEPT SELECT 2",
		"SELECT 1 EXCEPT ALL SELECT 2",
	} {
		require.Equal(t, Pos(len(sql)), parseOneStmt(t, sql).End(), sql)
	}
}
