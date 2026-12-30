package parser

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNaturalAndPasteJoinRejectConstraints(t *testing.T) {
	for _, tc := range []struct {
		sql       string
		errorText string
	}{
		{"SELECT * FROM t NATURAL JOIN u ON t.a = u.a", "NATURAL JOIN does not take ON"},
		{"SELECT * FROM t NATURAL LEFT JOIN u USING (a)", "NATURAL JOIN does not take USING"},
		{"SELECT * FROM t GLOBAL NATURAL JOIN u USING a", "NATURAL JOIN does not take USING"},
		{"SELECT * FROM t PASTE JOIN u ON t.a = u.a", "PASTE JOIN does not take ON"},
		{"SELECT * FROM t paste join u using (a)", "PASTE JOIN does not take USING"},
		{"SELECT * FROM t PASTE JOIN u JOIN v ON u.a = v.a", ""},
		{"SELECT * FROM t JOIN u ON t.a = u.a NATURAL JOIN v", ""},
	} {
		t.Run(tc.sql, func(t *testing.T) {
			_, err := NewParser(tc.sql).ParseStmts()
			if tc.errorText == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorContains(t, err, tc.errorText)
		})
	}
}

func TestJoinConstraintBeforeComma(t *testing.T) {
	for _, tc := range []struct {
		sql        string
		constraint string
		formatted  string
	}{
		{"SELECT * FROM a JOIN b ON a.x = b.x, c", "ON a.x = b.x", "SELECT * FROM a JOIN b ON a.x = b.x,c"},
		{"SELECT * FROM a JOIN b USING (x), c", "USING x", "SELECT * FROM a JOIN b USING (x),c"},
		{"SELECT * FROM a JOIN b USING (x, y), c", "USING x, y", "SELECT * FROM a JOIN b USING (x, y),c"},
	} {
		t.Run(tc.sql, func(t *testing.T) {
			join := parseOneStmt(t, tc.sql).(*SelectQuery).From.Expr.(*JoinExpr).Right.(*JoinExpr)
			require.Equal(t, tc.constraint, Format(join.Constraints))
			require.Equal(t, "c", Format(join.Right))

			formatted := Format(parseOneStmt(t, tc.sql))
			require.Equal(t, tc.formatted, formatted)
			require.Equal(t, formatted, Format(parseOneStmt(t, formatted)))
		})
	}

	// without brackets every name after USING is a column
	join := parseOneStmt(t, "SELECT * FROM a JOIN b USING x, c").(*SelectQuery).From.Expr.(*JoinExpr).Right.(*JoinExpr)
	require.Equal(t, "USING x, c", Format(join.Constraints))
	require.Nil(t, join.Right)
}

func TestNamedTableArgumentKeepsQuotes(t *testing.T) {
	for _, sql := range []string{
		`SELECT * FROM v("a-b"=1)`,
		"SELECT * FROM v(`a-b`=1)",
		`SELECT * FROM l JOIN r ON l.k = r.k,v("a-b"=1)`,
	} {
		require.Equal(t, sql, Format(parseOneStmt(t, sql)))
	}
}
