package parser

import "strings"

// intervalUnitCanonical maps every interval unit spelling ClickHouse accepts to
// its canonical IntervalKind name. The reference is parseIntervalKind.cpp, which
// accepts up to four spellings per kind: the singular keyword, its plural, the
// ODBC SQL_TSI_* form, and the short abbreviation. A kind lists fewer spellings
// where the server does: MICROSECOND has no short form, NANOSECOND has only NS.
//
// The canonical names match IntervalKind::toKeyword(), which is also the set of
// singular units this parser has always accepted.
var intervalUnitCanonical = map[string]string{
	"NANOSECOND":         "NANOSECOND",
	"NANOSECONDS":        "NANOSECOND",
	"SQL_TSI_NANOSECOND": "NANOSECOND",
	"NS":                 "NANOSECOND",

	"MICROSECOND":         "MICROSECOND",
	"MICROSECONDS":        "MICROSECOND",
	"SQL_TSI_MICROSECOND": "MICROSECOND",

	"MILLISECOND":         "MILLISECOND",
	"MILLISECONDS":        "MILLISECOND",
	"SQL_TSI_MILLISECOND": "MILLISECOND",
	"MS":                  "MILLISECOND",

	"SECOND":         "SECOND",
	"SECONDS":        "SECOND",
	"SQL_TSI_SECOND": "SECOND",
	"SS":             "SECOND",
	"S":              "SECOND",

	"MINUTE":         "MINUTE",
	"MINUTES":        "MINUTE",
	"SQL_TSI_MINUTE": "MINUTE",
	"MI":             "MINUTE",
	"N":              "MINUTE",

	"HOUR":         "HOUR",
	"HOURS":        "HOUR",
	"SQL_TSI_HOUR": "HOUR",
	"HH":           "HOUR",
	"H":            "HOUR",

	"DAY":         "DAY",
	"DAYS":        "DAY",
	"SQL_TSI_DAY": "DAY",
	"DD":          "DAY",
	"D":           "DAY",

	"WEEK":         "WEEK",
	"WEEKS":        "WEEK",
	"SQL_TSI_WEEK": "WEEK",
	"WK":           "WEEK",
	"WW":           "WEEK",

	"MONTH":         "MONTH",
	"MONTHS":        "MONTH",
	"SQL_TSI_MONTH": "MONTH",
	"MM":            "MONTH",
	"M":             "MONTH",

	"QUARTER":         "QUARTER",
	"QUARTERS":        "QUARTER",
	"SQL_TSI_QUARTER": "QUARTER",
	"QQ":              "QUARTER",
	"Q":               "QUARTER",

	"YEAR":         "YEAR",
	"YEARS":        "YEAR",
	"SQL_TSI_YEAR": "YEAR",
	"YYYY":         "YEAR",
	"YY":           "YEAR",
}

// canonicalIntervalUnit resolves an interval unit name to its canonical kind
// name, reporting whether the spelling is one ClickHouse accepts. Matching is
// case-insensitive, as on the server.
//
// Only the canonical name is returned; callers keep the author's spelling in the
// AST so formatting stays verbatim.
func canonicalIntervalUnit(name string) (string, bool) {
	canonical, ok := intervalUnitCanonical[strings.ToUpper(name)]
	return canonical, ok
}
