package parser

import (
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sebdah/goldie/v2"
	"github.com/stretchr/testify/require"
)

var runCompatible = flag.Bool("compatible", false, "run compatible test")

func TestParser_TableSettingsFunctionExpression(t *testing.T) {
	t.Parallel()

	tests := map[string]string{
		"function":        `CREATE TABLE t (timestamp DateTime64(9)) ENGINE = MergeTree ORDER BY timestamp SETTINGS table_disk = true, disk = disk(type = 's3_plain_rewritable', endpoint = 'from_env GCS_STORAGE_PATH_DATA', readonly = true)`,
		"nested function": `CREATE TABLE t (timestamp DateTime64(9)) ENGINE = MergeTree ORDER BY timestamp SETTINGS table_disk = true, disk = disk(name = 'cache', type = 'cache', path = 'from_env CACHE_PATH', max_size = 'from_env CACHE_SIZE', enable_filesystem_query_cache_limit = true, disk = disk(type = 's3_plain_rewritable', endpoint = '[HIDDEN]', readonly = '[HIDDEN]'))`,
	}

	for name, query := range tests {
		t.Run(name, func(t *testing.T) {
			exprs, err := NewParser(query).ParseStmts()
			require.NoError(t, err)
			require.Len(t, exprs, 1)
		})
	}
}

func TestParser_Compatible(t *testing.T) {
	if !*runCompatible {
		t.Skip("Compatible test runs only if -compatible is set")
	}
	dir := "./testdata/query/compatible/1_stateful"
	entries, err := os.ReadDir(dir)
	if err != nil {
		require.NoError(t, err)
	}

	for _, entry := range entries {
		if !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}

		t.Run(entry.Name(), func(t *testing.T) {
			fileBytes, err := os.ReadFile(filepath.Join(dir, entry.Name()))
			require.NoError(t, err)
			parser := Parser{
				lexer: NewLexer(string(fileBytes)),
			}
			_, err = parser.ParseStmts()
			require.NoError(t, err)
		})
	}
}

func TestParser_ParseStatements(t *testing.T) {
	for _, dir := range []string{"./testdata/dml", "./testdata/ddl", "./testdata/query", "./testdata/basic"} {
		outputDir := dir + "/output"
		entries, err := os.ReadDir(dir)
		if err != nil {
			require.NoError(t, err)
		}
		for _, entry := range entries {
			if !strings.HasSuffix(entry.Name(), ".sql") {
				continue
			}
			t.Run(entry.Name(), func(t *testing.T) {
				fileBytes, err := os.ReadFile(filepath.Join(dir, entry.Name()))
				require.NoError(t, err)
				parser := Parser{
					lexer: NewLexer(string(fileBytes)),
				}
				stmts, err := parser.ParseStmts()
				require.NoError(t, err)
				outputBytes, _ := json.MarshalIndent(stmts, "", "  ")
				g := goldie.New(t,
					goldie.WithNameSuffix(".golden.json"),
					goldie.WithDiffEngine(goldie.ColoredDiff),
					goldie.WithFixtureDir(outputDir))
				g.Assert(t, entry.Name(), outputBytes)
			})
		}
	}
}

func TestParser_Format(t *testing.T) {
	for _, dir := range []string{"./testdata/dml", "./testdata/ddl", "./testdata/query", "./testdata/basic"} {
		outputDir := dir + "/format"

		entries, err := os.ReadDir(dir)
		if err != nil {
			require.NoError(t, err)
		}
		for _, entry := range entries {
			if !strings.HasSuffix(entry.Name(), ".sql") {
				continue
			}
			t.Run(entry.Name(), func(t *testing.T) {
				fileBytes, err := os.ReadFile(filepath.Join(dir, entry.Name()))
				require.NoError(t, err)
				parser := Parser{
					lexer: NewLexer(string(fileBytes)),
				}
				stmts, err := parser.ParseStmts()
				require.NoError(t, err)
				var builder strings.Builder
				builder.WriteString("-- Origin SQL:\n")
				builder.Write(fileBytes)
				builder.WriteString("\n\n-- Format SQL:\n")
				var formatSQLBuilder strings.Builder
				for _, stmt := range stmts {
					formatSQLBuilder.WriteString(Format(stmt))
					formatSQLBuilder.WriteByte(';')
					formatSQLBuilder.WriteByte('\n')
				}
				formatSQL := formatSQLBuilder.String()
				builder.WriteString(formatSQL)
				validFormatSQL(t, formatSQL)
				g := goldie.New(t,
					goldie.WithNameSuffix(""),
					goldie.WithDiffEngine(goldie.ColoredDiff),
					goldie.WithFixtureDir(outputDir))
				g.Assert(t, entry.Name(), []byte(builder.String()))
			})
		}
	}
}

func TestParser_FormatBeautify(t *testing.T) {
	for _, dir := range []string{"./testdata/dml", "./testdata/ddl", "./testdata/query", "./testdata/basic"} {
		outputDir := dir + "/format/beautify"

		entries, err := os.ReadDir(dir)
		if err != nil {
			require.NoError(t, err)
		}
		for _, entry := range entries {
			if !strings.HasSuffix(entry.Name(), ".sql") {
				continue
			}
			t.Run(entry.Name(), func(t *testing.T) {
				fileBytes, err := os.ReadFile(filepath.Join(dir, entry.Name()))
				require.NoError(t, err)
				parser := Parser{
					lexer: NewLexer(string(fileBytes)),
				}
				stmts, err := parser.ParseStmts()
				require.NoError(t, err)
				var builder strings.Builder
				builder.WriteString("-- Origin SQL:\n")
				builder.Write(fileBytes)
				builder.WriteString("\n\n-- Beautify SQL:\n")
				for _, stmt := range stmts {
					formatter := NewFormatter()
					formatter.WithBeautify()
					formatter.WriteExpr(stmt)
					builder.WriteString(formatter.String())
					builder.WriteByte(';')
					builder.WriteByte('\n')
				}
				g := goldie.New(t,
					goldie.WithNameSuffix(""),
					goldie.WithDiffEngine(goldie.ColoredDiff),
					goldie.WithFixtureDir(outputDir))
				g.Assert(t, entry.Name(), []byte(builder.String()))
			})
		}
	}
}

// validFormatSQL Verify that the format sql can be re-parsed with consistent results
func validFormatSQL(t *testing.T, sql string) {
	parser := NewParser(sql)
	stmts, err := parser.ParseStmts()
	require.NoError(t, err)
	var builder strings.Builder
	for _, stmt := range stmts {
		builder.WriteString(Format(stmt))
		builder.WriteByte(';')
		builder.WriteByte('\n')
	}
	require.Equal(t, sql, builder.String())
}

func TestParser_InvalidSyntax(t *testing.T) {
	invalidSQLs := []string{
		"SELECT",
		// A CONSTRAINT needs CHECK or ASSUME and an expression, and has a name
		"CREATE TABLE t (a UInt8, CONSTRAINT c ASSUME) ENGINE = MergeTree ORDER BY a",
		"CREATE TABLE t (a UInt8, CONSTRAINT c a > 0) ENGINE = MergeTree ORDER BY a",
		"CREATE TABLE t (a UInt8, CONSTRAINT ASSUME a > 0) ENGINE = MergeTree ORDER BY a",
		"SELECT 1; SELECT",
		"SELECT 1 /*",
		"SELECT 1 +> 2",
		"SELECT * FROM",
		// NULLS needs FIRST or LAST, comes after the direction and before COLLATE, and a sorting key takes neither
		"SELECT a FROM t ORDER BY a NULLS",
		"SELECT a FROM t ORDER BY a NULLS LAST DESC",
		"SELECT a FROM t ORDER BY a COLLATE en",
		"SELECT a FROM t ORDER BY a COLLATE 'en' NULLS LAST",
		"CREATE TABLE t (a UInt8) ENGINE = MergeTree ORDER BY a NULLS LAST",
		"CREATE TABLE t (a String) ENGINE = MergeTree ORDER BY a COLLATE 'en'",
		// ORDER BY ALL takes only a direction and NULLS
		"SELECT a FROM t ORDER BY ALL COLLATE 'en'",
		"SELECT a FROM t ORDER BY ALL DESC NULLS LAST COLLATE 'en'",
		"SELECT a FROM t ORDER BY all WITH FILL",
		"CREATE TABLE t (a UInt8, INDEX i a TYPE minmax GRANULARITY) ENGINE = MergeTree ORDER BY a",
		"CREATE TABLE t (a UInt8, INDEX i a) ENGINE = MergeTree ORDER BY a",
		// PARTITION BY belongs to INSERT INTO FUNCTION only, before any column list; SETTINGS comes once, after it, and both need data after them
		"INSERT INTO t PARTITION BY a SELECT 1",
		"INSERT INTO t SETTINGS a = 1 SETTINGS b = 2 VALUES (1)",
		"INSERT INTO t SETTINGS a = 1",
		"INSERT INTO FUNCTION file('x.csv') PARTITION BY a",
		"INSERT INTO FUNCTION file('x.csv') (a, b) PARTITION BY a VALUES (1)",
		"INSERT INTO FUNCTION file('x.csv') SETTINGS a = 1 PARTITION BY a SELECT 1",
		// A backslash escapes the closing quote, so these identifiers are unclosed
		`SELECT 1 AS "a\"`,
		"SELECT 1 AS `a\\`",
		// WITH FILL error cases
		"SELECT n FROM t ORDER BY n WITH",                             // WITH without FILL
		"SELECT n FROM t ORDER BY n FILL",                             // FILL without WITH
		"SELECT n FROM t ORDER BY n WITH FILL FROM",                   // FROM without value
		"SELECT n FROM t ORDER BY n WITH FILL TO",                     // TO without value
		"SELECT n FROM t ORDER BY n WITH FILL STEP",                   // STEP without value
		"SELECT n FROM t ORDER BY n WITH FILL STALENESS",              // STALENESS without value
		"SELECT n FROM t ORDER BY n WITH FILL INTERPOLATE (x",         // Missing closing paren
		"SELECT n FROM t ORDER BY n WITH FILL INTERPOLATE x AS x + 1", // Missing parens around column list
		"ALTER TABLE foo_mv MODIFY QUERY AS SELECT * FROM baz",        // MODIFY QUERY followed by an invalid query
		// A sorting key is a single expression, so a key over several columns
		// is written as a tuple. A comma starts the next engine clause in
		// CREATE TABLE and the next clause in ALTER TABLE.
		"CREATE TABLE t (a DateTime, b String) ENGINE = MergeTree ORDER BY a, b",
		"ALTER TABLE t MODIFY ORDER BY a, b",
		// A broken column value must report an error, not stop the parser
		"CREATE TABLE t (x String DEFAULT CAST(a +, 'String'))",
		"CREATE TABLE t (x String MATERIALIZED a +)",
		"CREATE TABLE t (x String ALIAS a +)",
		// EXCEPT and INTERSECT take a quantifier or a query, and only one quantifier; after a column matcher
		// EXCEPT takes columns, and after any other item it is the set operator
		"SELECT 1 EXCEPT ALL",
		"SELECT 1 EXCEPT ALL ALL SELECT 2",
		"SELECT * EXCEPT ALL SELECT 1",
		"SELECT a EXCEPT b FROM t",
		// A TTL GROUP BY action only accepts a plain expression list; the
		// query-level modifiers are syntax errors for ClickHouse in a TTL.
		// (GROUP BY ALL and CUBE/ROLLUP(...) read as ordinary key
		// expressions there and are only rejected semantically.)
		"CREATE TABLE t (id UInt64, created DateTime) ENGINE = MergeTree() ORDER BY id TTL created + INTERVAL 1 DAY GROUP BY id WITH TOTALS",
		"CREATE TABLE t (id UInt64, created DateTime) ENGINE = MergeTree() ORDER BY id TTL created + INTERVAL 1 DAY GROUP BY id WITH ROLLUP",
		"CREATE TABLE t (id UInt64, created DateTime) ENGINE = MergeTree() ORDER BY id TTL created + INTERVAL 1 DAY GROUP BY id WITH CUBE",
		"CREATE TABLE t (id UInt64, created DateTime) ENGINE = MergeTree() ORDER BY id TTL created + INTERVAL 1 DAY GROUP BY GROUPING SETS (id)",
		// OR REPLACE is only accepted for MATERIALIZED VIEW under CREATE,
		// never under ATTACH
		"ATTACH OR REPLACE MATERIALIZED VIEW mv TO dest AS SELECT * FROM src",
		// A TTL GROUP BY key list is greedy: after the keys the comma
		// continues the list, so a trailing TTL action after a
		// comma-separated key is rejected by ClickHouse (unlike after a
		// complete SET assignment, where the comma starts the next TTL
		// rule).
		"CREATE TABLE t (id UInt64, created DateTime) ENGINE = MergeTree() ORDER BY id TTL created + INTERVAL 1 DAY GROUP BY id, created + INTERVAL 2 DAY DELETE",
		// A TTL WHERE clause belongs only to the DELETE action; ClickHouse
		// rejects it after GROUP BY, RECOMPRESS, and TO DISK/VOLUME.
		"CREATE TABLE t (id UInt64, created DateTime, x UInt64) ENGINE = MergeTree() ORDER BY id TTL created + INTERVAL 1 DAY GROUP BY id SET x = sum(x) WHERE id > 0",
		"CREATE TABLE t (id UInt64, created DateTime) ENGINE = MergeTree() ORDER BY id TTL created + INTERVAL 1 DAY GROUP BY id WHERE id > 0",
		"CREATE TABLE t (id UInt64, created DateTime) ENGINE = MergeTree() ORDER BY id TTL created + INTERVAL 1 DAY RECOMPRESS CODEC(ZSTD(1)) WHERE id > 0",
		"CREATE TABLE t (id UInt64, created DateTime) ENGINE = MergeTree() ORDER BY id TTL created + INTERVAL 1 DAY TO VOLUME 'v1' WHERE id > 0",
		// Invalid ARRAY JOIN types (only ARRAY JOIN, LEFT ARRAY JOIN, and INNER ARRAY JOIN are valid)
		"SELECT * FROM t RIGHT ARRAY JOIN arr AS a", // RIGHT ARRAY JOIN not supported
		"SELECT * FROM t FULL ARRAY JOIN arr AS a",  // FULL ARRAY JOIN not supported
		// ARRAY JOIN reads a column list, so it has no locality — in any spelling,
		// since modifiers keep their source case
		"SELECT * FROM t GLOBAL ARRAY JOIN arr AS a",
		"SELECT * FROM t LOCAL LEFT ARRAY JOIN arr AS a",
		"SELECT * FROM t GLOBAL array JOIN arr AS a",
		"SELECT * FROM t LOCAL left array JOIN arr AS a",
		// A join takes at most one locality, and it precedes the join type
		"SELECT * FROM t1 GLOBAL LOCAL JOIN t2 ON t1.a = t2.a",
		"SELECT * FROM t1 LEFT GLOBAL JOIN t2 ON t1.a = t2.a",
		// A locality without a join is not an alias, so it can't be dropped
		"SELECT * FROM t1 GLOBAL",
		"SELECT * FROM t1 LOCAL",
		// EXISTS takes one name, DICTIONARY and DATABASE are keywords that are never TEMPORARY and need a name, and a
		// database name is unqualified
		"EXISTS TEMPORARY dictionary",
		"EXISTS DATABASE",
		"EXISTS database.t",
		"EXISTS TEMPORARY DICTIONARY x",
		"EXISTS DATABASE d.x",
		"EXISTS TABLE t, u",
		"EXISTS TABLE t ON CLUSTER c",
		"EXISTS TEMPORARY DATABASE d",
		"SELECT * FROM t global",
		"SELECT * FROM t1 GLOBAL JOIN t2 ON t1.a = t2.a GLOBAL",
		"SELECT * FROM t1 GLOBAL WHERE a = 1",
		"SELECT * FROM t1 LOCAL SETTINGS max_threads = 1",
		// GLOBAL is a keyword everywhere, never an implicit alias
		"SELECT a GLOBAL FROM t",
		"SELECT a GLOBAL, b FROM t",
		// GLOBAL is an operator only before IN/NOT IN, and LOCAL is never one
		"SELECT * FROM t WHERE a GLOBAL LIKE 'x'",
		"SELECT * FROM t WHERE a GLOBAL NOT LIKE 'x'",
		"SELECT * FROM t WHERE a GLOBAL BETWEEN 1 AND 2",
		// IF EXISTS comes before IF EMPTY, a list needs a name after each comma, and DETACH takes a single name
		"DROP TABLE IF EMPTY IF EXISTS t",
		"DROP DATABASE IF EMPTY IF EXISTS d",
		"DROP TABLE t,",
		"DETACH TABLE t, u",
		"SELECT * FROM t WHERE a NOT GLOBAL IN (SELECT 1)",
		"SELECT * FROM t WHERE a GLOBAL GLOBAL IN (SELECT 1)",
		"SELECT * FROM t WHERE a LOCAL IN (SELECT 1)",
		"SELECT * FROM t WHERE a LOCAL NOT IN (SELECT 1)",
		"00e1d",    // invalid number that leaves curToken nil
		"CREATE--", // trailing comment pushes p.Pos() past end of input (wrapError out-of-range)
		// Inputs that previously caused a nil-pointer dereference while
		// formatting the error message at EOF (p.current() is nil).
		"ALTER ",
		"SELECT*FROM A(0A",
		"SET A=",
		// EXPLAIN needs a statement, takes comma-separated options, and explains only a query, CREATE TABLE, INSERT or
		// SYSTEM (AST takes any statement, QUERY TREE only a query)
		"EXPLAIN PLAN",
		"EXPLAIN PLAN header = 1 actions = 1 SELECT 1",
		"EXPLAIN EXPLAIN SELECT 1",
		"EXPLAIN SHOW TABLES",
		"EXPLAIN PLAN DROP TABLE t",
		"EXPLAIN QUERY TREE INSERT INTO t VALUES (1)",
		// An operator as the last token of the input is missing its right
		// operand. The infix loop used to stop before it, so the operator
		// either reached the statement parser as unexpected trailing input or,
		// when it was a keyword, was read as an implicit alias.
		"SELECT a +",
		// DROP FUNCTION, NAMED COLLECTION, WORKLOAD and RESOURCE take a single name, NAMED needs COLLECTION, and there is
		// no DETACH for them
		"DROP FUNCTION f, g",
		"DROP NAMED",
		"DETACH FUNCTION f",
		"SELECT a GLOBAL",
		"SELECT a REGEXP",
		"SELECT * FROM t WHERE a AND",
		// A parenthesized select must still be closed and UNION still needs
		// ALL or DISTINCT
		"(SELECT 1",
		"(SELECT 1) UNION SELECT 2",
		// ClickHouse rejects a set operator once SETTINGS is bound to a
		// parenthesized group
		"(SELECT 1) SETTINGS max_threads=1 UNION ALL SELECT 2",
		// AS at the very end of an ORDER BY item leaves no token to check for SELECT
		"SELECT * FROM t ORDER BY a AS",
		// DETACH has PERMANENTLY before SYNC, no TEMPORARY, no USER or ROLE, and DROP has no PERMANENTLY
		"DETACH TABLE t SYNC PERMANENTLY",
		"DETACH TEMPORARY TABLE t",
		"DETACH USER u",
		"DROP TABLE t PERMANENTLY",
		// WITH TIES follows LIMIT n or LIMIT m, n only
		"SELECT a FROM t ORDER BY a LIMIT 2 OFFSET 1 WITH TIES",
		"SELECT a FROM t ORDER BY a LIMIT 2 WITH TIES OFFSET 1",
		"SELECT a FROM t ORDER BY a OFFSET 1 WITH TIES",
		"SELECT a FROM t ORDER BY a LIMIT 2 WITH",
		"SELECT a FROM t ORDER BY a LIMIT 1 WITH TIES BY a",
		// a leading SEMI or ANTI takes LEFT or RIGHT only
		"SELECT * FROM t1 ANTI INNER JOIN t2 ON t1.a = t2.a",
		"SELECT * FROM t1 ANTI ANY LEFT JOIN t2 ON t1.a = t2.a",
		// TRUNCATE: LIKE only goes with the TABLES forms, before ON CLUSTER and takes a string literal, ALL TABLES needs
		// FROM, and it takes one name
		"TRUNCATE DATABASE d LIKE 'a%'",
		"TRUNCATE TABLES FROM d LIKE concat('a', 'b')",
		"TRUNCATE ALL TABLES FROM d ON CLUSTER c LIKE 'a%'",
		"TRUNCATE ALL TABLES",
		"TRUNCATE TABLE t, u",
		// arguments of a parameterized view call
		"SELECT * FROM db.v(a = {x})",      // query parameter without a type
		"SELECT * FROM db.v(a = {'k': 1})", // not a query parameter
		"SELECT * FROM db.v(a = [1, )",     // unterminated array
		"SELECT * FROM db.v(a = 1)(b = 2)", // a call takes one argument list
		"SELECT * FROM db.t (SELECT 1)",    // a subquery cannot follow a table name
		// QUALIFY takes one expression and sits between WINDOW and ORDER BY
		"SELECT a FROM t QUALIFY",
		"SELECT a FROM t QUALIFY a = 1, a = 2",
		// INTO OUTFILE options come in a fixed order and before FORMAT; only one SETTINGS and one FORMAT may follow the
		// output clauses, no set operator follows INTO OUTFILE or that SETTINGS, and only a statement has them
		"SELECT 1 INTO OUTFILE 'x.csv' UNION ALL SELECT 2",
		"SELECT 1 INTO OUTFILE 'x.csv' FORMAT CSV FORMAT TSV",
		"SELECT 1 INTO OUTFILE 'x.csv' SETTINGS a = 1 FORMAT CSV FORMAT TSV",
		"SELECT * FROM (SELECT 1 INTO OUTFILE 'x.csv')",
		"INSERT INTO t SELECT 1 INTO OUTFILE 'x.csv'",
		"SELECT 1 FORMAT CSV SETTINGS a = 1 UNION ALL SELECT 2",
		"SELECT 1 FORMAT CSV SETTINGS a = 1 FORMAT TSV",
		"(SELECT 1) FORMAT CSV SETTINGS a = 1 FORMAT TSV",
		"(SELECT 1) SETTINGS a = 1 INTO OUTFILE 'x.csv'",
		"SELECT 1 INTO OUTFILE 'x.csv' AND STDOUT APPEND",
		"SELECT 1 INTO OUTFILE 'x.csv' TRUNCATE APPEND",
		"SELECT 1 INTO OUTFILE 'x.csv' COMPRESSION 'gzip' APPEND",
		"SELECT 1 INTO OUTFILE 'x.csv' LEVEL 3",
		"SELECT 1 FORMAT CSV INTO OUTFILE 'x.csv'",
		"SELECT 1 FORMAT CSV SETTINGS a = 1 SETTINGS b = 2",
		"(SELECT 1) SETTINGS a = 1 FORMAT CSV SETTINGS b = 2",
		"SELECT a FROM t QUALIFY a = 1 QUALIFY a = 2",
		"SELECT a FROM t ORDER BY a QUALIFY a = 1",
		"SELECT a FROM t QUALIFY a = 1 HAVING a = 1",
		"SELECT a FROM t QUALIFY a = 1 WINDOW w AS (PARTITION BY a)",
		"SELECT a FROM t qualify", // not a table alias
		"SELECT a qualify",        // not a column alias
		"SELECT a qualify FROM t", // not a column alias
		// a tuple element index ends a qualified column
		"SELECT t.a.1.:Int64 FROM t",
	}
	for _, sql := range invalidSQLs {
		parser := NewParser(sql)
		_, err := parser.ParseStmts()
		require.Error(t, err, "Expected error for SQL: %s", sql)
	}
}

func TestParser_FinalTokenConsumption(t *testing.T) {
	for _, suffix := range []string{"", " ", ";", " -- trailing comment", " /* trailing comment */"} {
		t.Run(suffix, func(t *testing.T) {
			for _, sql := range []string{"SELECT", "SELECT 1; SELECT"} {
				stmts, err := NewParser(sql + suffix).ParseStmts()
				require.Error(t, err, "SQL: %s", sql+suffix)
				require.Nil(t, stmts)
			}

			stmts, err := NewParser("SELECT 1; SELECT 2" + suffix).ParseStmts()
			require.NoError(t, err)
			require.Len(t, stmts, 2)
			require.Equal(t, "SELECT 2", Format(stmts[1]))
		})
	}

	for _, sql := range []string{"", " ", ";;", "-- comment", "/* comment */"} {
		stmts, err := NewParser(sql).ParseStmts()
		require.NoError(t, err)
		require.Empty(t, stmts)
	}
}

func TestParser_ParenthesizedSetOperationOperands(t *testing.T) {
	// A parenthesized operand becomes a group node, so the operator after
	// ')' binds to the whole group instead of leaking into its chain.
	stmts, err := NewParser("(SELECT 1 UNION DISTINCT SELECT 2) UNION ALL SELECT 3").ParseStmts()
	require.NoError(t, err)
	require.Len(t, stmts, 1)

	group, ok := stmts[0].(*SelectQuery)
	require.True(t, ok)
	require.NotNil(t, group.InnerQuery)
	require.NotNil(t, group.InnerQuery.Union)
	require.Equal(t, SetQuantifierDistinct, group.InnerQuery.SetQuantifier)
	require.NotNil(t, group.Union)
	require.Equal(t, SetQuantifierAll, group.SetQuantifier)
	require.Nil(t, group.InnerQuery.Union.Union)

	stmts, err = NewParser("SELECT a FROM ((SELECT 1 AS a) UNION ALL (SELECT 2 AS a))").ParseStmts()
	require.NoError(t, err)
	require.Len(t, stmts, 1)

	outer, ok := stmts[0].(*SelectQuery)
	require.True(t, ok)
	joinTable, ok := outer.From.Expr.(*JoinTableExpr)
	require.True(t, ok)
	subQuery, ok := joinTable.Table.Expr.(*SubQuery)
	require.True(t, ok)
	require.NotNil(t, subQuery.Select.InnerQuery)
	require.NotNil(t, subQuery.Select.Union)
	require.NotNil(t, subQuery.Select.Union.InnerQuery)

	// Grouping survives the round trip: ClickHouse gives INTERSECT higher
	// precedence than UNION, so dropping the parens would change semantics.
	sql := "(SELECT 1 UNION ALL SELECT 2) INTERSECT SELECT 2"
	stmts, err = NewParser(sql).ParseStmts()
	require.NoError(t, err)
	require.Len(t, stmts, 1)
	require.Equal(t, sql, Format(stmts[0]))

	// SETTINGS and FORMAT after ')' bind to the group.
	stmts, err = NewParser("(SELECT 1) SETTINGS max_threads=1 FORMAT JSONEachRow").ParseStmts()
	require.NoError(t, err)
	require.Len(t, stmts, 1)

	group, ok = stmts[0].(*SelectQuery)
	require.True(t, ok)
	require.NotNil(t, group.InnerQuery)
	require.NotNil(t, group.Settings)
	require.NotNil(t, group.Format)
}
