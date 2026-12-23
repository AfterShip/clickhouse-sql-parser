package parser

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDetachEnd(t *testing.T) {
	for _, sql := range []string{
		"DETACH TABLE t PERMANENTLY",
		"DETACH DATABASE d ON CLUSTER c PERMANENTLY",
	} {
		require.Equal(t, Pos(len(sql)), parseOneStmt(t, sql).End(), sql)
	}
}
