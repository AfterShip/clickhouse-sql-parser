package parser

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestConstraintPosAndEnd(t *testing.T) {
	for _, constraint := range []string{
		"CONSTRAINT c CHECK a > 0",
		"CONSTRAINT c ASSUME a > 0",
	} {
		sql := "CREATE TABLE t (a UInt8, " + constraint + ") ENGINE = Memory"
		create, ok := parseOneStmt(t, sql).(*CreateTable)
		require.True(t, ok, sql)
		clause := create.TableSchema.Columns[1]
		require.Equal(t, constraint, sql[clause.Pos():clause.End()], sql)
	}
}
