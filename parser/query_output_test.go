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
		"SELECT 1 INTO OUTFILE 'x.csv' SETTINGS a = 1 FORMAT CSV",
		"(SELECT 1) INTO OUTFILE 'x.csv' SETTINGS a = 1 FORMAT CSV",
		"SELECT 1 UNION ALL SELECT 2 INTO OUTFILE 'x.csv' FORMAT CSV SETTINGS a = 1",
	} {
		require.Equal(t, Pos(len(sql)), parseOneStmt(t, sql).End(), sql)
	}
}

// The output clauses belong to the whole statement, so they are on the first SELECT of its set operations.
func TestQueryOutputIsOnTheFirstSelect(t *testing.T) {
	query, ok := parseOneStmt(t, "SELECT 1 UNION ALL SELECT 2 INTO OUTFILE 'o' FORMAT CSV SETTINGS max_threads = 1").(*SelectQuery)
	require.True(t, ok)
	require.NotNil(t, query.IntoOutfile)
	require.NotNil(t, query.Format)
	require.NotNil(t, query.OutputSettings)
	require.Nil(t, query.Union.IntoOutfile)
	require.Nil(t, query.Union.Format)
	require.Nil(t, query.Union.OutputSettings)
	require.Equal(t, "SELECT 1 UNION ALL SELECT 2 INTO OUTFILE 'o' FORMAT CSV SETTINGS max_threads=1", Format(query))

	// A FORMAT that the last SELECT has read stays there, and the SETTINGS after it is the statement's.
	query, ok = parseOneStmt(t, "SELECT 1 UNION ALL SELECT 2 FORMAT CSV SETTINGS max_threads = 1").(*SelectQuery)
	require.True(t, ok)
	require.NotNil(t, query.Union.Format)
	require.NotNil(t, query.OutputSettings)
	require.Nil(t, query.Union.OutputSettings)
}
