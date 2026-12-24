package parser

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestUpdateStmtEnd(t *testing.T) {
	for _, sql := range []string{
		"UPDATE t SET a = 1 WHERE b = 2",
		"UPDATE db.t ON CLUSTER c SET a = 1, b = 2 IN PARTITION 'p' WHERE b > 2",
		"UPDATE t SET a = 1 WHERE b = 2 SETTINGS mutations_sync = 1",
	} {
		require.Equal(t, Pos(len(sql)), parseOneStmt(t, sql).End(), sql)
	}
}

func TestUpdateStmtPartitionAllEnd(t *testing.T) {
	sql := "UPDATE t SET a = 1 IN PARTITION ALL WHERE 1"
	update, ok := parseOneStmt(t, sql).(*UpdateStmt)
	require.True(t, ok)
	require.Equal(t, Pos(len("UPDATE t SET a = 1 IN PARTITION ALL")), update.InPartition.End())
}
