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
