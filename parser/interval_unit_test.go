package parser

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// intervalUnitSpellings lists every unit spelling ClickHouse accepts for an
// INTERVAL, keyed by the canonical IntervalKind name. The reference is
// parseIntervalKind.cpp: the singular keyword, its plural, the ODBC SQL_TSI_*
// form, and the short abbreviation. MICROSECOND has no short form; NANOSECOND
// has only NS.
//
// Verified against clickhouse local 26.12.1.1643. Keep this list and
// intervalUnitCanonical in sync; TestIntervalUnitTableMatchesSpellings below
// fails if they drift.
var intervalUnitSpellings = map[string][]string{
	"NANOSECOND":  {"NANOSECOND", "NANOSECONDS", "SQL_TSI_NANOSECOND", "NS"},
	"MICROSECOND": {"MICROSECOND", "MICROSECONDS", "SQL_TSI_MICROSECOND"},
	"MILLISECOND": {"MILLISECOND", "MILLISECONDS", "SQL_TSI_MILLISECOND", "MS"},
	"SECOND":      {"SECOND", "SECONDS", "SQL_TSI_SECOND", "SS", "S"},
	"MINUTE":      {"MINUTE", "MINUTES", "SQL_TSI_MINUTE", "MI", "N"},
	"HOUR":        {"HOUR", "HOURS", "SQL_TSI_HOUR", "HH", "H"},
	"DAY":         {"DAY", "DAYS", "SQL_TSI_DAY", "DD", "D"},
	"WEEK":        {"WEEK", "WEEKS", "SQL_TSI_WEEK", "WK", "WW"},
	"MONTH":       {"MONTH", "MONTHS", "SQL_TSI_MONTH", "MM", "M"},
	"QUARTER":     {"QUARTER", "QUARTERS", "SQL_TSI_QUARTER", "QQ", "Q"},
	"YEAR":        {"YEAR", "YEARS", "SQL_TSI_YEAR", "YYYY", "YY"},
}

func allIntervalUnitSpellings() []string {
	spellings := make([]string, 0, 51)
	for _, canonical := range canonicalUnitOrder {
		spellings = append(spellings, intervalUnitSpellings[canonical]...)
	}
	return spellings
}

// canonicalUnitOrder keeps the assertion order deterministic: a map iteration
// would reorder subtests between runs.
var canonicalUnitOrder = []string{
	"NANOSECOND", "MICROSECOND", "MILLISECOND", "SECOND", "MINUTE", "HOUR",
	"DAY", "WEEK", "MONTH", "QUARTER", "YEAR",
}

// TestIntervalUnitTableMatchesSpellings pins the parser table against the
// reference list above, so a spelling can only be added or removed in both
// places at once.
func TestIntervalUnitTableMatchesSpellings(t *testing.T) {
	expected := make(map[string]string, 51)
	for canonical, spellings := range intervalUnitSpellings {
		for _, spelling := range spellings {
			require.NotContains(t, expected, spelling, "%q is listed under two kinds", spelling)
			expected[spelling] = canonical
		}
	}

	require.Len(t, expected, len(intervalUnitCanonical),
		"the reference list and intervalUnitCanonical hold different numbers of spellings")
	for spelling, canonical := range expected {
		got, ok := canonicalIntervalUnit(spelling)
		require.True(t, ok, "intervalUnitCanonical rejects %q", spelling)
		require.Equal(t, canonical, got, "canonical kind for %q", spelling)
	}
}

// TestIntervalUnitAcceptsEveryClickHouseSpelling parses each accepted spelling
// in the positions that take an INTERVAL and asserts the AST keeps the author's
// spelling verbatim, which is what makes formatting round-trip.
func TestIntervalUnitAcceptsEveryClickHouseSpelling(t *testing.T) {
	for _, unit := range allIntervalUnitSpellings() {
		t.Run(unit, func(t *testing.T) {
			for _, sql := range []string{
				fmt.Sprintf("SELECT toStartOfInterval(ts, INTERVAL 30 %s) FROM t", unit),
				fmt.Sprintf("SELECT * FROM t WHERE ts + INTERVAL 30 %s > now()", unit),
				fmt.Sprintf("SELECT sum(x) OVER (ORDER BY y RANGE BETWEEN INTERVAL 2 %s PRECEDING AND CURRENT ROW) FROM t", unit),
			} {
				stmts, err := NewParser(sql).ParseStmts()
				require.NoError(t, err, sql)
				require.Len(t, stmts, 1, sql)

				var units []*Ident
				Walk(stmts[0], func(node Expr) bool {
					if interval, ok := node.(*IntervalExpr); ok {
						units = append(units, interval.Unit)
					}
					return true
				})
				require.Len(t, units, 1, "expected one IntervalExpr in %s", sql)
				require.Equal(t, unit, units[0].Name,
					"the AST must keep the spelling the author wrote")
			}
		})
	}
}

// TestIntervalUnitFormatsVerbatim locks the round-trip: formatting must not
// rewrite a spelling, so re-parsing the output reproduces it byte for byte.
func TestIntervalUnitFormatsVerbatim(t *testing.T) {
	for _, unit := range allIntervalUnitSpellings() {
		sql := fmt.Sprintf("SELECT INTERVAL 30 %s", unit)
		formatted := Format(mustParseOne(t, sql))
		require.Equal(t, sql, formatted)
		require.Equal(t, formatted, Format(mustParseOne(t, formatted)),
			"formatting %q must be idempotent", sql)
	}
}

// TestIntervalUnitIsCaseInsensitive matches the server, which folds the unit
// before looking it up.
func TestIntervalUnitIsCaseInsensitive(t *testing.T) {
	for _, sql := range []string{
		"SELECT INTERVAL 30 minutes",
		"SELECT INTERVAL 30 MiNuTeS",
		"SELECT INTERVAL 30 sql_tsi_minute",
		"SELECT INTERVAL 30 ms",
	} {
		expr := parseSelectItemExpr(t, sql)
		interval, ok := expr.(*IntervalExpr)
		require.True(t, ok, "expected *IntervalExpr, got %T", expr)
		require.Equal(t, strings.ToUpper(sql[strings.LastIndexByte(sql, ' ')+1:]),
			strings.ToUpper(interval.Unit.Name))
	}
}

// TestIntervalUnitRejectsUnknownUnit keeps the validator strict: ClickHouse
// rejects each of these, plurals of SQL_TSI_* included.
//
// A unit followed by a second unit is deliberately not in this list: the server
// reads `INTERVAL 30 D S` as an interval of days aliased S, which this parser
// already does.
func TestIntervalUnitRejectsUnknownUnit(t *testing.T) {
	for _, unit := range []string{
		"MINUT", "MINUTS", "DAYY", "DALY", "WEEKY", "MONTHES", "YEARS2",
		"NANOSECS", "MICROSECS", "MMS", "MSMS", "YYY", "QQ2", "S_", "DAYS_",
		"MINUTE2", "SQL_TSI_MINUTES", "SQL_TSI_YEAR_S", "",
	} {
		t.Run("INTERVAL_"+unit, func(t *testing.T) {
			_, err := NewParser("SELECT INTERVAL 30 " + unit).ParseStmts()
			require.Error(t, err, "%q is not an interval unit", unit)
		})
		t.Run("EXTRACT_"+unit, func(t *testing.T) {
			_, err := NewParser("SELECT EXTRACT(" + unit + " FROM ts) FROM t").ParseStmts()
			require.Error(t, err, "%q is not an EXTRACT unit", unit)
		})
	}
}

// TestIntervalUnitAsColumnStillWorks guards the cost of recognising the new
// spellings as keywords: ClickHouse lets every one of them name a column, and
// the parser must keep reading them there.
func TestIntervalUnitAsColumnStillWorks(t *testing.T) {
	for _, unit := range allIntervalUnitSpellings() {
		t.Run(unit, func(t *testing.T) {
			for _, sql := range []string{
				fmt.Sprintf("SELECT %s FROM t", unit),
				fmt.Sprintf("SELECT a FROM t WHERE %s = 1", unit),
				fmt.Sprintf("SELECT a AS %s FROM t", unit),
				fmt.Sprintf("SELECT %s + 1 FROM t", unit),
			} {
				_, err := NewParser(sql).ParseStmts()
				require.NoError(t, err, sql)
			}
		})
	}
}

// TestIntervalUnitWithoutAsAliasStillWins pins the ambiguity ClickHouse
// resolves in favour of the alias: `SELECT 30 minutes` is `30 AS minutes`, not
// an interval, while `INTERVAL 30 minutes` is the interval.
func TestIntervalUnitWithoutAsAliasStillWins(t *testing.T) {
	for _, unit := range allIntervalUnitSpellings() {
		t.Run(unit, func(t *testing.T) {
			stmts, err := NewParser("SELECT 30 " + unit + ", 1 FROM t").ParseStmts()
			require.NoError(t, err)
			require.Len(t, stmts, 1)
			query, ok := stmts[0].(*SelectQuery)
			require.True(t, ok, "expected *SelectQuery, got %T", stmts[0])
			require.Len(t, query.SelectItems, 2)
			require.NotNil(t, query.SelectItems[0].Alias,
				"%q must be read as a bare alias, not an interval unit", unit)
			require.Equal(t, unit, Format(query.SelectItems[0].Alias))
		})
	}
}

// TestIntervalUnitInRefreshAndExtractClauses covers the other two grammars that
// take a bare interval unit rather than the INTERVAL operator: REFRESH EVERY (and
// its OFFSET) in a refreshable materialized view, and EXTRACT <unit> FROM.
func TestIntervalUnitInRefreshAndExtractClauses(t *testing.T) {
	for _, unit := range allIntervalUnitSpellings() {
		t.Run(unit, func(t *testing.T) {
			refresh := fmt.Sprintf(
				"CREATE MATERIALIZED VIEW mv REFRESH EVERY 6 %s OFFSET 1 %s TO db.t AS SELECT 1", unit, unit)
			_, err := NewParser(refresh).ParseStmts()
			require.NoError(t, err, refresh)

			extract, err := NewParser(
				fmt.Sprintf("SELECT EXTRACT(%s FROM ts) FROM t", unit)).ParseStmts()
			require.NoError(t, err, "EXTRACT")
			require.Len(t, extract, 1)
		})
	}
}

func mustParseOne(t *testing.T, sql string) Expr {
	t.Helper()
	stmts, err := NewParser(sql).ParseStmts()
	require.NoError(t, err)
	require.Len(t, stmts, 1)
	return stmts[0]
}

// TestIntervalSignedValue covers a sign right after INTERVAL. Only the unit
// tells `INTERVAL -1 DAY` apart from a column named interval minus one.
func TestIntervalSignedValue(t *testing.T) {
	for _, sql := range []string{
		"SELECT INTERVAL -1 DAY",
		"SELECT INTERVAL +1 DAY",
		"SELECT INTERVAL -(a + 1) DAY",
		"SELECT INTERVAL -1 DAY AS x",
	} {
		interval, ok := parseSelectItemExpr(t, sql).(*IntervalExpr)
		require.True(t, ok, sql)
		require.Equal(t, "DAY", interval.Unit.Name, sql)
	}

	for _, sql := range []string{
		"SELECT interval - 1",
		"SELECT interval + 1 AS day",
		"SELECT interval - 1 FROM t",
		"SELECT interval - 1 x FROM t",
	} {
		operation, ok := parseSelectItemExpr(t, sql).(*BinaryOperation)
		require.True(t, ok, sql)
		require.Equal(t, "interval", operation.LeftExpr.(*Ident).Name, sql)
	}
}
