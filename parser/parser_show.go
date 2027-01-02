package parser

import (
	"fmt"
	"strings"
)

type showModifier uint8

const (
	showModExtended showModifier = 1 << iota
	showModFull
	showModChanged
	showModTemporary
)

func (p *Parser) parseShowStmt(pos Pos) (*ShowStmt, error) {
	if err := p.expectKeyword(KeywordShow); err != nil {
		return nil, err
	}

	// ClickHouse accepts prefix modifiers strictly in EXTENDED -> FULL -> CHANGED -> TEMPORARY order.
	// Consuming each at most once in canonical order rejects duplicates and out-of-order modifiers automatically.
	stmt := &ShowStmt{
		ShowPos:   pos,
		Extended:  p.tryConsumeKeywords(KeywordExtended),
		Full:      p.tryConsumeKeywords(KeywordFull),
		Changed:   p.tryConsumeKeywords(KeywordChanged),
		Temporary: p.tryConsumeKeywords(KeywordTemporary),
	}

	if err := p.parseShowTarget(stmt); err != nil {
		return nil, err
	}
	if err := p.tryParseShowOutput(stmt); err != nil {
		return nil, err
	}
	stmt.StatementEnd = stmt.End()
	return stmt, nil
}

func (p *Parser) parseShowTarget(stmt *ShowStmt) error {
	switch {
	case p.matchKeyword(KeywordCreate):
		return p.parseShowCreate(stmt)
	case p.matchOneOfKeywords(KeywordTables, KeywordDictionaries):
		return p.parseShowTables(stmt)
	case p.matchOneOfKeywords(KeywordDatabases, KeywordClusters, KeywordMerges):
		return p.parseShowDatabasesLike(stmt)
	case p.matchKeyword(KeywordCluster):
		return p.parseShowCluster(stmt)
	case p.matchOneOfKeywords(KeywordColumns, KeywordFields):
		return p.parseShowColumns(stmt)
	case p.matchOneOfKeywords(KeywordIndexes, KeywordIndex, KeywordIndices, KeywordKeys):
		return p.parseShowIndexes(stmt)
	case p.matchKeyword(KeywordSettings):
		return p.parseShowSettings(stmt)
	case p.matchKeyword(KeywordFunctions):
		return p.parseShowFunctions(stmt)
	case p.matchOneOfKeywords(KeywordProcesslist, KeywordEngines, KeywordPrivileges, KeywordAccess):
		stmt.ShowType, stmt.StatementEnd = p.consumeKeywordEnd()
		return checkShowModifiers(stmt, 0)
	default:
		return fmt.Errorf("expected a SHOW target such as CREATE, DATABASES, TABLES or COLUMNS, got %q", p.currentTokenString())
	}
}

func (p *Parser) parseShowFunctions(stmt *ShowStmt) error {
	stmt.ShowType, stmt.StatementEnd = p.consumeKeywordEnd()
	if err := checkShowModifiers(stmt, 0); err != nil {
		return err
	}
	return p.tryParseShowLike(stmt, false)
}

// parseShowCreate parses CREATE [TEMPORARY] [TABLE | VIEW | DICTIONARY | DATABASE] name.
func (p *Parser) parseShowCreate(stmt *ShowStmt) error {
	stmt.ShowType = KeywordCreate
	if err := checkShowModifiers(stmt, 0); err != nil {
		return err
	}
	_ = p.lexer.consumeToken()
	stmt.Temporary = p.tryConsumeKeywords(KeywordTemporary)

	switch {
	case p.matchOneOfKeywords(KeywordTable, KeywordView, KeywordDictionary):
		kind, _ := p.consumeKeywordEnd()
		stmt.ShowType = KeywordCreate + " " + kind
	case p.tryConsumeKeywords(KeywordDatabase):
		stmt.ShowType = KeywordCreate + " " + KeywordDatabase
		db, err := p.parseIdent()
		if err != nil {
			return err
		}
		stmt.Database = db
		return nil
	}

	target, err := p.parseTableIdentifier(p.Pos())
	if err != nil {
		return err
	}
	stmt.Target = target
	return nil
}

func (p *Parser) parseShowTables(stmt *ShowStmt) error {
	stmt.ShowType, stmt.StatementEnd = p.consumeKeywordEnd()
	allowed := showModFull
	if stmt.ShowType == KeywordTables {
		allowed |= showModTemporary
	}
	if err := checkShowModifiers(stmt, allowed); err != nil {
		return err
	}

	var err error
	if stmt.Database, err = p.tryParseShowFromDatabase(); err != nil {
		return err
	}
	if err = p.tryParseShowLikeOrWhere(stmt, true); err != nil {
		return err
	}
	stmt.Limit, err = p.tryParseShowLimit()
	return err
}

func (p *Parser) parseShowDatabasesLike(stmt *ShowStmt) error {
	stmt.ShowType, stmt.StatementEnd = p.consumeKeywordEnd()
	if err := checkShowModifiers(stmt, showModFull); err != nil {
		return err
	}
	if err := p.tryParseShowLike(stmt, true); err != nil {
		return err
	}

	var err error
	stmt.Limit, err = p.tryParseShowLimit()
	return err
}

func (p *Parser) parseShowCluster(stmt *ShowStmt) error {
	stmt.ShowType, stmt.StatementEnd = p.consumeKeywordEnd()
	if err := checkShowModifiers(stmt, showModFull); err != nil {
		return err
	}
	if p.matchTokenKind(TokenKindString) {
		name, err := p.parseString(p.Pos())
		stmt.ClusterName = name
		return err
	}

	name, err := p.parseIdent()
	stmt.ClusterName = name
	return err
}

func (p *Parser) parseShowColumns(stmt *ShowStmt) error {
	stmt.ShowType, stmt.StatementEnd = p.consumeKeywordEnd()
	if err := checkShowModifiers(stmt, showModExtended|showModFull); err != nil {
		return err
	}
	if err := p.parseShowTableTarget(stmt); err != nil {
		return err
	}
	if err := p.tryParseShowLikeOrWhere(stmt, true); err != nil {
		return err
	}

	var err error
	stmt.Limit, err = p.tryParseShowLimit()
	return err
}

func (p *Parser) parseShowIndexes(stmt *ShowStmt) error {
	stmt.ShowType, stmt.StatementEnd = p.consumeKeywordEnd()
	if err := checkShowModifiers(stmt, showModExtended); err != nil {
		return err
	}
	if err := p.parseShowTableTarget(stmt); err != nil {
		return err
	}

	var err error
	stmt.Where, err = p.tryParseShowWhere()
	return err
}

func (p *Parser) parseShowSettings(stmt *ShowStmt) error {
	stmt.ShowType, stmt.StatementEnd = p.consumeKeywordEnd()
	if err := checkShowModifiers(stmt, showModFull|showModChanged); err != nil {
		return err
	}
	if err := p.tryParseShowLike(stmt, false); err != nil {
		return err
	}
	if stmt.LikePattern == nil {
		return fmt.Errorf("expected LIKE or ILIKE after SHOW SETTINGS, got %q", p.currentTokenString())
	}
	return nil
}

// parseShowTableTarget parses `FROM | IN [db.]table` or `FROM | IN table [FROM | IN db]`.
// ClickHouse rejects a trailing `FROM | IN db` when the table name is already qualified as `db.table`.
func (p *Parser) parseShowTableTarget(stmt *ShowStmt) error {
	if !p.matchOneOfKeywords(KeywordFrom, KeywordIn) {
		return fmt.Errorf("expected FROM or IN after SHOW %s, got %q", stmt.ShowType, p.currentTokenString())
	}
	_ = p.lexer.consumeToken()

	table, err := p.parseTableIdentifier(p.Pos())
	if err != nil {
		return err
	}
	stmt.Target = table

	if table.Database == nil {
		stmt.Database, err = p.tryParseShowFromDatabase()
		return err
	}
	return nil
}

func (p *Parser) tryParseShowFromDatabase() (*Ident, error) {
	if !p.matchOneOfKeywords(KeywordFrom, KeywordIn) {
		return nil, nil
	}
	_ = p.lexer.consumeToken()
	return p.parseIdent()
}

func (p *Parser) tryParseShowLike(stmt *ShowStmt, allowNot bool) error {
	if allowNot && p.tryConsumeKeywords(KeywordNot) {
		stmt.NotLike = true
	}

	if !p.matchOneOfKeywords(KeywordLike, KeywordIlike) {
		if stmt.NotLike {
			return fmt.Errorf("expected LIKE or ILIKE after NOT, got %q", p.currentTokenString())
		}
		return nil
	}

	stmt.LikeType, _ = p.consumeKeywordEnd()
	pattern, err := p.parseString(p.Pos())
	if err != nil {
		return err
	}
	stmt.LikePattern = pattern
	return nil
}

func (p *Parser) tryParseShowLikeOrWhere(stmt *ShowStmt, allowNot bool) error {
	if err := p.tryParseShowLike(stmt, allowNot); err != nil || stmt.LikePattern != nil {
		return err
	}
	var err error
	stmt.Where, err = p.tryParseShowWhere()
	return err
}

func (p *Parser) tryParseShowWhere() (Expr, error) {
	if !p.tryConsumeKeywords(KeywordWhere) {
		return nil, nil
	}
	return p.parseExpr(p.Pos())
}

func (p *Parser) tryParseShowLimit() (Expr, error) {
	if !p.tryConsumeKeywords(KeywordLimit) {
		return nil, nil
	}
	return p.parseExpr(p.Pos())
}

func (p *Parser) tryParseShowOutput(stmt *ShowStmt) error {
	if p.tryConsumeKeywords(KeywordInto) {
		if err := p.expectKeyword(KeywordOutfile); err != nil {
			return err
		}
		outFile, err := p.parseString(p.Pos())
		if err != nil {
			return err
		}
		stmt.OutFile = outFile
	}

	if p.tryConsumeKeywords(KeywordFormat) {
		switch {
		case p.matchTokenKind(TokenKindString):
			format, err := p.parseString(p.Pos())
			if err != nil {
				return err
			}
			stmt.Format = format
		case p.matchTokenKind(TokenKindIdent):
			token := p.current()
			_ = p.lexer.consumeToken()
			stmt.FormatIsName = true
			stmt.Format = &StringLiteral{
				LiteralPos: token.Pos,
				LiteralEnd: token.End,
				Literal:    token.String,
			}
		default:
			return fmt.Errorf("expected format specification after FORMAT, got %q", p.currentTokenString())
		}
	}
	return nil
}

func (p *Parser) consumeKeywordEnd() (string, Pos) {
	tok := p.current()
	_ = p.lexer.consumeToken()
	return strings.ToUpper(tok.String), tok.End
}

func checkShowModifiers(stmt *ShowStmt, allowed showModifier) error {
	checks := []struct {
		set  bool
		flag showModifier
		name string
	}{
		{stmt.Extended, showModExtended, KeywordExtended},
		{stmt.Full, showModFull, KeywordFull},
		{stmt.Changed, showModChanged, KeywordChanged},
		{stmt.Temporary, showModTemporary, KeywordTemporary},
	}
	for _, m := range checks {
		if m.set && allowed&m.flag == 0 {
			return fmt.Errorf("SHOW %s does not take %s", stmt.ShowType, m.name)
		}
	}
	return nil
}
