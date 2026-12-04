package parser

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestExistsStmtEnd(t *testing.T) {
	for _, sql := range []string{
		"EXISTS db.t",
		"EXISTS DATABASE d",
	} {
		require.Equal(t, Pos(len(sql)), parseOneStmt(t, sql).End(), sql)
	}
}
