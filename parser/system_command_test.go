package parser

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSystemCommandEnd(t *testing.T) {
	for _, sql := range []string{
		"SYSTEM RELOAD CONFIG",
		"SYSTEM RELOAD USERS ON CLUSTER c",
		"SYSTEM STOP MERGES ON CLUSTER c db.t",
		"SYSTEM ENABLE FAILPOINT x",
		"SYSTEM DROP MARK CACHE",
		"SYSTEM DROP DNS CACHE ON CLUSTER c",
	} {
		require.Equal(t, Pos(len(sql)), parseOneStmt(t, sql).End(), sql)
	}
}
