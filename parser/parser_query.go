package parser

import (
	"errors"
	"fmt"
	"strings"

	"slices"
)

func (p *Parser) tryParseWithClause(pos Pos) (*WithClause, error) {
	if !p.matchKeyword(KeywordWith) {
		return nil, nil
	}
	return p.parseWithClause(pos)
}

func (p *Parser) parseWithClause(pos Pos) (*WithClause, error) {
	if err := p.expectKeyword(KeywordWith); err != nil {
		return nil, err
	}

	cteExpr, err := p.parseCTEStmt(p.Pos())
	if err != nil {
		return nil, err
	}
	ctes := []*CTEStmt{cteExpr}
	for {
		token, consumeErr := p.tryConsumeTokenKind(TokenKindComma)
		if consumeErr != nil {
			return nil, consumeErr
		}
		if token == nil {
			break
		}
		cteExpr, err := p.parseCTEStmt(p.Pos())
		if err != nil {
			return nil, err
		}
		ctes = append(ctes, cteExpr)
	}

	return &WithClause{
		WithPos: pos,
		CTEs:    ctes,
		EndPos:  ctes[len(ctes)-1].End(),
	}, nil
}

func (p *Parser) tryParseTopClause(pos Pos) (*TopClause, error) {
	if !p.matchKeyword(KeywordTop) {
		return nil, nil
	}
	return p.parseTopClause(pos)
}

func (p *Parser) parseTopClause(pos Pos) (*TopClause, error) {
	if err := p.expectKeyword(KeywordTop); err != nil {
		return nil, err
	}

	number, err := p.parseNumber(p.Pos())
	if err != nil {
		return nil, err
	}
	topEnd := number.End()

	withTies := false
	if p.tryConsumeKeywords(KeywordWith) {
		topEnd = p.End()
		if err := p.expectKeyword(KeywordTies); err != nil {
			return nil, err
		}
		withTies = true
	}
	return &TopClause{
		TopPos:   pos,
		TopEnd:   topEnd,
		Number:   number,
		WithTies: withTies,
	}, nil
}

func (p *Parser) tryParseDistinctOn(pos Pos) (*DistinctOn, error) {
	if !p.matchKeyword(KeywordOn) {
		return nil, nil
	}
	return p.parseDistinctOn(pos)
}

func (p *Parser) parseDistinctOn(pos Pos) (*DistinctOn, error) {
	if err := p.expectKeyword(KeywordOn); err != nil {
		return nil, err
	}

	if err := p.expectTokenKind(TokenKindLParen); err != nil {
		return nil, err
	}

	col, err := p.ParseNestedIdentifier(p.Pos())
	if err != nil {
		return nil, err
	}
	idents := []*NestedIdentifier{col}

	for p.matchTokenKind(TokenKindComma) {
		_ = p.lexer.consumeToken()

		col, err = p.ParseNestedIdentifier(p.Pos())
		if err != nil {
			return nil, err
		}
		idents = append(idents, col)
	}

	if err := p.expectTokenKind(TokenKindRParen); err != nil {
		return nil, err
	}

	return &DistinctOn{
		Idents:        idents,
		DistinctOnPos: pos,
		DistinctOnEnd: p.Pos(),
	}, nil
}

func (p *Parser) tryParseFromClause(pos Pos) (*FromClause, error) {
	if !p.matchKeyword(KeywordFrom) {
		return nil, nil
	}
	return p.parseFromClause(pos)
}

func (p *Parser) parseFromClause(pos Pos) (*FromClause, error) {
	if err := p.expectKeyword(KeywordFrom); err != nil {
		return nil, err
	}

	expr, err := p.parseJoinExpr(p.Pos())
	if err != nil {
		return nil, err
	}
	return &FromClause{
		FromPos: pos,
		Expr:    expr,
	}, nil
}

func (p *Parser) tryParseJoinConstraints(pos Pos) (Expr, error) {
	switch {
	case p.tryConsumeKeywords(KeywordOn):
		// ON takes one expression: a comma after it starts the next table.
		onPos := p.Pos()
		onExpr, err := p.parseColumnsExpr(onPos)
		if err != nil {
			return nil, err
		}
		return &OnClause{
			OnPos: pos,
			On: &ColumnExprList{
				ListPos: onPos,
				ListEnd: onExpr.End(),
				Items:   []Expr{onExpr},
			},
		}, nil
	case p.tryConsumeKeywords(KeywordUsing):
		lparen, consumeErr := p.tryConsumeTokenKind(TokenKindLParen)
		if consumeErr != nil {
			return nil, consumeErr
		}
		hasParen := lparen != nil
		columnExprList, err := p.parseColumnExprListWithLParen(p.Pos())
		if err != nil {
			return nil, err
		}
		if hasParen {
			if err := p.expectTokenKind(TokenKindRParen); err != nil {
				return nil, err
			}
		}
		return &UsingClause{
			UsingPos: pos,
			Using:    columnExprList,
		}, nil
	}
	return nil, nil
}

func (p *Parser) parseJoinType(_ Pos) []string {
	var modifiers []string
	switch {
	case p.tryConsumeKeywords(KeywordCross): // cross join
		modifiers = append(modifiers, KeywordCross)
	case p.matchKeyword(KeywordPaste):
		modifiers = append(modifiers, p.current().String)
		_ = p.lexer.consumeToken()
	case p.matchKeyword(KeywordNatural):
		// NATURAL takes a join kind but no strictness, as on the server.
		modifiers = append(modifiers, p.current().String)
		_ = p.lexer.consumeToken()
		if p.matchKeyword(KeywordInner) {
			modifiers = append(modifiers, p.current().String)
			_ = p.lexer.consumeToken()
		} else if p.matchOneOfKeywords(KeywordLeft, KeywordRight, KeywordFull) {
			modifiers = append(modifiers, p.current().String)
			_ = p.lexer.consumeToken()
			if p.matchKeyword(KeywordOuter) {
				modifiers = append(modifiers, p.current().String)
				_ = p.lexer.consumeToken()
			}
		}
	case p.matchKeyword(KeywordAny), p.matchKeyword(KeywordAll):
		modifiers = append(modifiers, p.current().String)
		_ = p.lexer.consumeToken()
		if p.matchKeyword(KeywordFull) {
			modifiers = append(modifiers, p.current().String)
			_ = p.lexer.consumeToken()
		}
		if p.matchKeyword(KeywordLeft) || p.matchKeyword(KeywordRight) || p.matchKeyword(KeywordInner) || p.matchKeyword(KeywordOuter) {
			modifiers = append(modifiers, p.current().String)
			_ = p.lexer.consumeToken()
		}
	case p.matchKeyword(KeywordSemi), p.matchKeyword(KeywordAnti), p.matchKeyword(KeywordAsof):
		// Strictness may come first, as in ANTI LEFT JOIN. ClickHouse prints
		// joins in this order, so stored view definitions use it.
		modifiers = append(modifiers, p.current().String)
		_ = p.lexer.consumeToken()
		if p.matchKeyword(KeywordLeft) || p.matchKeyword(KeywordRight) {
			modifiers = append(modifiers, p.current().String)
			_ = p.lexer.consumeToken()
		}
		if p.matchKeyword(KeywordOuter) {
			modifiers = append(modifiers, p.current().String)
			_ = p.lexer.consumeToken()
		}
	case p.matchKeyword(KeywordInner):
		modifiers = append(modifiers, p.current().String)
		_ = p.lexer.consumeToken()
		if p.matchKeyword(KeywordAll) || p.matchKeyword(KeywordAny) || p.matchKeyword(KeywordAsof) || p.matchKeyword(KeywordArray) {
			modifiers = append(modifiers, p.current().String)
			_ = p.lexer.consumeToken()
		}
	case p.matchKeyword(KeywordLeft):
		modifiers = append(modifiers, p.current().String)
		_ = p.lexer.consumeToken()
		if p.matchKeyword(KeywordOuter) {
			modifiers = append(modifiers, p.current().String)
			_ = p.lexer.consumeToken()
		}
		if p.matchKeyword(KeywordSemi) || p.matchKeyword(KeywordAnti) ||
			p.matchKeyword(KeywordAny) || p.matchKeyword(KeywordAll) ||
			p.matchKeyword(KeywordAsof) || p.matchKeyword(KeywordArray) {
			modifiers = append(modifiers, p.current().String)
			_ = p.lexer.consumeToken()
		}
	case p.matchKeyword(KeywordRight):
		modifiers = append(modifiers, p.current().String)
		_ = p.lexer.consumeToken()
		if p.matchKeyword(KeywordOuter) {
			modifiers = append(modifiers, p.current().String)
			_ = p.lexer.consumeToken()
		}
		if p.matchKeyword(KeywordSemi) || p.matchKeyword(KeywordAnti) ||
			p.matchKeyword(KeywordAny) || p.matchKeyword(KeywordAll) ||
			p.matchKeyword(KeywordAsof) {
			modifiers = append(modifiers, p.current().String)
			_ = p.lexer.consumeToken()
		}
	case p.matchKeyword(KeywordFull):
		modifiers = append(modifiers, p.current().String)
		_ = p.lexer.consumeToken()
		if p.matchKeyword(KeywordOuter) {
			modifiers = append(modifiers, p.current().String)
			_ = p.lexer.consumeToken()
		}
		if p.matchKeyword(KeywordAll) || p.matchKeyword(KeywordAny) {
			modifiers = append(modifiers, p.current().String)
			_ = p.lexer.consumeToken()
		}
	case p.matchKeyword(KeywordArray):
		modifiers = append(modifiers, p.current().String)
		_ = p.lexer.consumeToken()
	}
	return modifiers
}

func (p *Parser) parseJoinTableExpr(_ Pos) (Expr, error) {
	switch {
	case p.matchTokenKind(TokenKindIdent), p.matchTokenKind(TokenKindString), p.matchTokenKind(TokenKindLParen),
		p.isFormatTableFunction():
		tableExpr, err := p.parseTableExpr(p.Pos())
		if err != nil {
			return nil, err
		}
		statementEnd := tableExpr.End()

		hasFinal := p.matchKeyword(KeywordFinal)
		if hasFinal {
			statementEnd = p.End()
			_ = p.lexer.consumeToken()
		}

		sampleRatio, err := p.tryParseSampleClause(p.Pos())
		if err != nil {
			return nil, err
		}
		if sampleRatio != nil {
			statementEnd = sampleRatio.End()
		}
		return &JoinTableExpr{
			Table:        tableExpr,
			SampleRatio:  sampleRatio,
			HasFinal:     hasFinal,
			StatementEnd: statementEnd,
		}, nil
	default:
		return nil, fmt.Errorf("expected table name or subquery, got %s", fmt.Sprintf("%v", p.currentTokenKind()))
	}
}

// parseJoinModifiers parses the modifiers that may precede JOIN: an optional
// GLOBAL/LOCAL locality followed by the join type. When a consumed locality
// turns out not to precede a join, it rewinds the lexer and returns nil,
// leaving the keyword for the caller to reject.
func (p *Parser) parseJoinModifiers(pos Pos) ([]string, error) {
	if !p.matchOneOfKeywords(KeywordGlobal, KeywordLocal) {
		return p.parseJoinType(pos), nil
	}

	savedState := p.lexer.saveState()
	locality := p.current()
	_ = p.lexer.consumeToken()

	joinType := p.parseJoinType(p.Pos())
	if len(joinType) == 0 && !p.matchKeyword(KeywordJoin) {
		p.lexer.restoreState(savedState)
		return nil, nil
	}

	// ARRAY JOIN reads a column list rather than a distributed table, so it has
	// no locality. Modifiers keep their source spelling, hence EqualFold.
	if slices.ContainsFunc(joinType, func(modifier string) bool {
		return strings.EqualFold(modifier, KeywordArray)
	}) {
		// point at the locality, not at wherever the join op stopped
		return nil, &ParseError{
			Pos: locality.Pos,
			Got: locality,
			Msg: fmt.Sprintf("%s cannot be combined with ARRAY JOIN", locality.String),
		}
	}

	return append([]string{locality.String}, joinType...), nil
}

// peekJoinAfterLocality reports whether the current GLOBAL/LOCAL keyword is
// followed by a join operator, leaving the lexer where it found it. Expression
// parsing uses it to tell a locality apart from the GLOBAL IN operator.
func (p *Parser) peekJoinAfterLocality() bool {
	savedState := p.lexer.saveState()
	defer p.lexer.restoreState(savedState)

	modifiers, err := p.parseJoinModifiers(p.Pos())
	if err != nil {
		// A malformed locality join such as GLOBAL ARRAY JOIN still belongs
		// to the FROM clause, which reports the error.
		return true
	}

	return modifiers != nil && p.matchKeyword(KeywordJoin)
}

func (p *Parser) parseJoinRightExpr(pos Pos) (expr Expr, err error) {
	var rightExpr Expr
	var modifiers []string
	comma, err := p.tryConsumeTokenKind(TokenKindComma)
	if err != nil {
		return nil, err
	}
	switch {
	case comma != nil:
		return p.parseJoinExpr(p.Pos())
	default:
		// GLOBAL/LOCAL only says how the right-hand table is distributed, so
		// the join type still follows it: `GLOBAL LEFT JOIN` is a LEFT join.
		modifiers, err = p.parseJoinModifiers(p.Pos())
		if err != nil {
			return nil, err
		}
	}

	if len(modifiers) != 0 && !p.matchKeyword(KeywordJoin) {
		return nil, fmt.Errorf("expected JOIN, got %s", p.currentTokenKind())
	}
	if !p.tryConsumeKeywords(KeywordJoin) {
		return nil, nil
	}

	modifiers = append(modifiers, KeywordJoin)

	// Check if this is an ARRAY JOIN
	if slices.ContainsFunc(modifiers, func(modifier string) bool {
		return strings.EqualFold(modifier, KeywordArray)
	}) {
		// For ARRAY JOIN, parse column expression list instead of table expression
		expr, err = p.parseColumnExprList(p.Pos())
		if err != nil {
			return nil, err
		}

		// ARRAY JOIN doesn't have constraints (ON/USING)
		// try parse next join
		rightExpr, err = p.parseJoinRightExpr(p.Pos())
		if err != nil {
			return nil, err
		}
		return &JoinExpr{
			JoinPos:     pos,
			Left:        expr,
			Right:       rightExpr,
			Modifiers:   modifiers,
			Constraints: nil,
		}, nil
	}

	expr, err = p.parseJoinTableExpr(p.Pos())
	if err != nil {
		return nil, err
	}
	// NATURAL derives its keys and PASTE matches rows by position, so neither
	// takes a predicate.
	if i := slices.IndexFunc(modifiers, func(modifier string) bool {
		return strings.EqualFold(modifier, KeywordNatural) || strings.EqualFold(modifier, KeywordPaste)
	}); i >= 0 && p.matchOneOfKeywords(KeywordOn, KeywordUsing) {
		return nil, &ParseError{
			Pos: p.Pos(),
			Got: p.current(),
			Msg: fmt.Sprintf("%s JOIN does not take %s", strings.ToUpper(modifiers[i]), strings.ToUpper(p.current().String)),
		}
	}
	constrains, err := p.tryParseJoinConstraints(p.Pos())
	if err != nil {
		return nil, err
	}

	// try parse next join
	rightExpr, err = p.parseJoinRightExpr(p.Pos())
	if err != nil {
		return nil, err
	}
	return &JoinExpr{
		JoinPos:     pos,
		Left:        expr,
		Right:       rightExpr,
		Modifiers:   modifiers,
		Constraints: constrains,
	}, nil
}

func (p *Parser) parseJoinExpr(pos Pos) (expr Expr, err error) {
	if expr, err = p.parseJoinTableExpr(p.Pos()); err != nil {
		return nil, err
	}
	rightExpr, err := p.parseJoinRightExpr(p.Pos())
	if err != nil {
		return nil, err
	}
	if rightExpr == nil {
		return expr, nil
	}
	return &JoinExpr{
		JoinPos: pos,
		Left:    expr,
		Right:   rightExpr,
	}, nil
}

// tableAliasRestrictedKeywords are the non-reserved keywords that can follow a
// table, so they never name it without AS (`FROM t FINAL`, `FROM t LEFT JOIN u`):
// the non-reserved part of ClickHouse's ParserAlias::restricted_keywords, plus
// LOCAL, which this parser reads only as a join locality.
var tableAliasRestrictedKeywords = NewSet(
	KeywordAll, KeywordAnti, KeywordAny, KeywordArray, KeywordAsof,
	KeywordFinal, KeywordFull, KeywordGlobal, KeywordIntersect, KeywordJoin,
	KeywordLeft, KeywordLocal, KeywordNatural, KeywordPaste, KeywordQualify,
	KeywordRight, KeywordSample, KeywordSemi,
)

// matchTableAliasWithoutAs reports whether the current token aliases table
// without AS, as in `FROM t ip`.
func (p *Parser) matchTableAliasWithoutAs(table Expr) bool {
	if !p.matchTokenKind(TokenKindIdent) {
		return false
	}
	if p.currentTokenKind() != TokenKindKeyword {
		return true
	}
	switch keyword := strings.ToUpper(p.current().String); keyword {
	case KeywordComment:
		// COMMENT before a string ends the query of a view or table, as on the server
		return !p.peekTokenKind(TokenKindString)
	case KeywordUuid:
		// the server reads UUID after a table name as `t UUID 'uuid'`, never as an alias
		_, isTableName := table.(*TableIdentifier)
		return !isTableName
	case KeywordOver:
		// the server reads OVER after a table function as its window clause, never as an alias
		_, isTableFunction := table.(*TableFunctionExpr)
		return !isTableFunction
	default:
		return !tableAliasRestrictedKeywords.Contains(keyword)
	}
}

// isFormatTableFunction reports whether the current token starts a call of the
// format table function. FORMAT is reserved for the output clause, which takes a
// format name instead of a bracket.
func (p *Parser) isFormatTableFunction() bool {
	return p.matchKeyword(KeywordFormat) && p.peekTokenKind(TokenKindLParen)
}

func (p *Parser) parseTableExpr(pos Pos) (*TableExpr, error) {
	var expr Expr
	var err error
	switch {
	case p.isFormatTableFunction():
		name, err := p.parseAnyKeyword()
		if err != nil {
			return nil, err
		}
		tableArgs, err := p.parseTableArgList(p.Pos())
		if err != nil {
			return nil, err
		}
		expr = &TableFunctionExpr{
			Name: name,
			Args: tableArgs,
		}
	case p.matchTokenKind(TokenKindString), p.matchTokenKind(TokenKindIdent):
		// table name
		tableIdentifier, err := p.parseTableIdentifier(p.Pos())
		if err != nil {
			return nil, err
		}
		// it's a table name
		if !p.matchTokenKind(TokenKindLParen) { // database.table
			expr = tableIdentifier
		} else {
			// table function expr
			tableArgs, err := p.parseTableArgList(p.Pos())
			if err != nil {
				return nil, err
			}
			// A parameterized view is called like a table function and can
			// be qualified with its database: db.view(name = value).
			var name Expr = tableIdentifier.Table
			if tableIdentifier.Database != nil {
				name = tableIdentifier
			}
			expr = &TableFunctionExpr{
				Name: name,
				Args: tableArgs,
			}
		}
	case p.matchTokenKind(TokenKindLParen):
		expr, err = p.parseSubQuery(p.Pos())
	default:
		return nil, errors.New("expect table name or subquery")
	}
	if err != nil {
		return nil, err
	}

	tableEnd := expr.End()
	if p.tryConsumeKeywords(KeywordAs) {
		// After AS the token can only be an alias name, so even reserved
		// keywords are accepted (e.g. `FROM t AS from`).
		alias, err := p.parseAnyKeyword()
		if err != nil {
			return nil, err
		}
		expr = &AliasExpr{
			Expr:     expr,
			AliasPos: alias.Pos(),
			Alias:    alias,
		}
		tableEnd = expr.End()
	} else if p.matchTableAliasWithoutAs(expr) {
		alias, err := p.parseIdent()
		if err != nil {
			return nil, err
		}
		expr = &AliasExpr{
			Expr:     expr,
			AliasPos: alias.Pos(),
			Alias:    alias,
		}
		tableEnd = expr.End()
	}

	isFinalExist := false
	if p.tryConsumeKeywords(KeywordFinal) {
		switch expr.(type) {
		case *TableFunctionExpr:
			return nil, errors.New("table function doesn't support FINAL")
		case *SelectQuery:
			return nil, errors.New("subquery doesn't support FINAL")
		}
		isFinalExist = true
		tableEnd = expr.End()
	}

	return &TableExpr{
		TablePos: pos,
		TableEnd: tableEnd,
		Expr:     expr,
		HasFinal: isFinalExist,
	}, nil
}

func (p *Parser) tryParsePrewhereClause(pos Pos) (*PrewhereClause, error) {
	if !p.matchKeyword(KeywordPrewhere) {
		return nil, nil
	}
	return p.parsePrewhereClause(pos)
}
func (p *Parser) parsePrewhereClause(pos Pos) (*PrewhereClause, error) {
	if err := p.expectKeyword(KeywordPrewhere); err != nil {
		return nil, err
	}

	expr, err := p.parseExpr(p.Pos())
	if err != nil {
		return nil, err
	}
	return &PrewhereClause{
		PrewherePos: pos,
		Expr:        expr,
	}, nil
}

func (p *Parser) tryParseWhereClause(pos Pos) (*WhereClause, error) {
	if !p.matchKeyword(KeywordWhere) {
		return nil, nil
	}
	return p.parseWhereClause(pos)
}

func (p *Parser) parseWhereClause(pos Pos) (*WhereClause, error) {
	if err := p.expectKeyword(KeywordWhere); err != nil {
		return nil, err
	}

	expr, err := p.parseExpr(p.Pos())
	if err != nil {
		return nil, err
	}
	return &WhereClause{
		WherePos: pos,
		Expr:     expr,
	}, nil
}

func (p *Parser) tryParseGroupByClause(pos Pos) (*GroupByClause, error) {
	if !p.matchKeyword(KeywordGroup) {
		return nil, nil
	}
	return p.parseGroupByClause(pos)
}

// syntax: groupByClause? (WITH (CUBE | ROLLUP))? (WITH TOTALS)?
func (p *Parser) parseGroupByClause(pos Pos) (*GroupByClause, error) {
	if err := p.expectKeyword(KeywordGroup); err != nil {
		return nil, err
	}
	if err := p.expectKeyword(KeywordBy); err != nil {
		return nil, err
	}

	var expr Expr
	var err error
	var groupByEnd Pos
	aggregateType := ""
	switch {
	case p.matchKeyword(KeywordCube) || p.matchKeyword(KeywordRollup):
		aggregateType = p.current().String
		_ = p.lexer.consumeToken()
		expr, err = p.parseFunctionParams(p.Pos())
	case p.tryConsumeKeywords(KeywordGrouping, KeywordSets):
		aggregateType = "GROUPING SETS"
		expr, err = p.parseFunctionParams(p.Pos())
	case p.matchKeyword(KeywordAll):
		// GROUP BY ALL has no expression list; the clause ends at ALL itself
		groupByEnd = p.End()
		_ = p.lexer.consumeToken()
		aggregateType = "ALL"
	default:
		expr, err = p.parseColumnExprListWithLParen(p.Pos())
	}
	if err != nil {
		return nil, err
	}
	if expr != nil {
		groupByEnd = expr.End()
	}
	groupBy := &GroupByClause{
		GroupByPos:    pos,
		GroupByEnd:    groupByEnd,
		AggregateType: aggregateType,
		Expr:          expr,
	}

	// parse WITH CUBE, ROLLUP, TOTALS
	for p.tryConsumeKeywords(KeywordWith) {
		// the clause now extends to the CUBE/ROLLUP/TOTALS token; capture its
		// end before it is consumed
		keywordEnd := p.End()
		switch {
		case p.tryConsumeKeywords(KeywordCube):
			groupBy.WithCube = true
		case p.tryConsumeKeywords(KeywordRollup):
			groupBy.WithRollup = true
		case p.tryConsumeKeywords(KeywordTotals):
			groupBy.WithTotals = true
		default:
			return nil, fmt.Errorf("expected CUBE, ROLLUP or TOTALS, got %s", p.currentTokenKind())
		}
		groupBy.GroupByEnd = keywordEnd
	}

	return groupBy, nil
}

func (p *Parser) tryParseLimitAfterLimitByClause(pos Pos) (*LimitClause, error) {
	if !p.matchKeyword(KeywordLimit) {
		return nil, nil
	}

	return p.parseLimitClause(pos)
}

func (p *Parser) tryParseLimitClause(pos Pos) (*LimitClause, error) {
	if !p.matchKeyword(KeywordLimit) && !p.matchKeyword(KeywordOffset) {
		return nil, nil
	}

	return p.parseLimitClause(pos)
}

func (p *Parser) parseLimitClause(pos Pos) (*LimitClause, error) {
	var limit Expr
	var offset Expr
	var err error
	var withTies bool
	var withTiesEnd Pos
	if p.tryConsumeKeywords(KeywordLimit) {
		limit, err = p.parseExpr(p.Pos())
		if err != nil {
			return nil, err
		}

		// ClickHouse accepts WITH TIES after LIMIT n and LIMIT m, n, but not
		// after LIMIT n OFFSET m.
		if p.tryConsumeKeywords(KeywordOffset) {
			offset, err = p.parseExpr(p.Pos())
		} else if token, consumeErr := p.tryConsumeTokenKind(TokenKindComma); consumeErr != nil {
			return nil, consumeErr
		} else if token != nil {
			offset = limit
			limit, err = p.parseExpr(p.Pos())
			if err == nil {
				withTiesEnd, withTies = p.tryConsumeWithTies()
			}
		} else {
			withTiesEnd, withTies = p.tryConsumeWithTies()
		}
	} else if p.tryConsumeKeywords(KeywordOffset) {
		offset, err = p.parseExpr(p.Pos())
	}

	if err != nil {
		return nil, err
	}

	return &LimitClause{
		LimitPos:    pos,
		Limit:       limit,
		Offset:      offset,
		WithTies:    withTies,
		WithTiesEnd: withTiesEnd,
	}, nil
}

// tryConsumeWithTies consumes WITH TIES and returns the end of TIES. WITH also
// starts other clauses, so the lexer is rewound unless TIES follows.
func (p *Parser) tryConsumeWithTies() (Pos, bool) {
	if !p.matchKeyword(KeywordWith) {
		return 0, false
	}
	savedState := p.lexer.saveState()
	_ = p.lexer.consumeToken()
	if !p.matchKeyword(KeywordTies) {
		p.lexer.restoreState(savedState)
		return 0, false
	}
	withTiesEnd := p.End()
	_ = p.lexer.consumeToken()
	return withTiesEnd, true
}

func (p *Parser) tryParseLimitByClause(pos Pos) (Expr, error) {
	if !p.matchKeyword(KeywordLimit) {
		return nil, nil
	}
	return p.parseLimitByClause(pos)
}

func (p *Parser) parseBetweenClause(expr Expr, not bool) (*BetweenClause, error) {
	if err := p.expectKeyword(KeywordBetween); err != nil {
		return nil, err
	}

	betweenExpr, err := p.parseSubExpr(p.Pos(), operatorPrecedence(TokenKind(KeywordBetween)))
	if err != nil {
		return nil, err
	}

	andPos := p.Pos()
	if err := p.expectKeyword(KeywordAnd); err != nil {
		return nil, err
	}

	andExpr, err := p.parseSubExpr(p.Pos(), operatorPrecedence(TokenKind(KeywordBetween)))
	if err != nil {
		return nil, err
	}

	return &BetweenClause{
		Expr:    expr,
		Not:     not,
		Between: betweenExpr,
		AndPos:  andPos,
		And:     andExpr,
	}, nil
}

func (p *Parser) parseLimitByClause(pos Pos) (Expr, error) {
	limit, err := p.parseLimitClause(pos)
	if err != nil {
		return nil, err
	}

	var by *ColumnExprList
	if !p.matchKeyword(KeywordBy) {
		return limit, nil
	}
	if limit.WithTies {
		return nil, fmt.Errorf("WITH TIES cannot be combined with LIMIT BY")
	}
	_ = p.lexer.consumeToken()
	if by, err = p.parseColumnExprListWithLParen(p.Pos()); err != nil {
		return nil, err
	}
	return &LimitByClause{
		Limit:  limit,
		ByExpr: by,
	}, nil
}

func (p *Parser) tryParseWindowFrameClause(pos Pos) (*WindowFrameClause, error) {
	if !p.matchKeyword(KeywordRows) && !p.matchKeyword(KeywordRange) {
		return nil, nil
	}
	return p.parseWindowFrameClause(pos)
}

func (p *Parser) parseWindowFrameClause(pos Pos) (*WindowFrameClause, error) {
	var windowFrameType string
	if p.matchKeyword(KeywordRows) || p.matchKeyword(KeywordRange) {
		windowFrameType = p.current().String
		_ = p.lexer.consumeToken()
	} else {
		return nil, fmt.Errorf("expected ROWS or RANGE for window frame")
	}

	var expr Expr
	if p.tryConsumeKeywords(KeywordBetween) {
		left, err := p.parseFrameExtent()
		if err != nil {
			return nil, err
		}
		andPos := p.Pos()
		if err := p.expectKeyword(KeywordAnd); err != nil {
			return nil, err
		}
		right, err := p.parseFrameExtent()
		if err != nil {
			return nil, err
		}
		expr = &BetweenClause{
			Between: left,
			AndPos:  andPos,
			And:     right,
		}
	} else {
		// single extent
		extent, err := p.parseFrameExtent()
		if err != nil {
			return nil, err
		}
		expr = extent
	}

	return &WindowFrameClause{
		FramePos: pos,
		Type:     windowFrameType,
		Extend:   expr,
	}, nil
}

// parseFrameExtent parses a single frame extent
func (p *Parser) parseFrameExtent() (Expr, error) {
	switch {
	case p.matchKeyword(KeywordCurrent):
		return p.parseFrameCurrentRow()
	case p.matchKeyword(KeywordUnbounded):
		return p.parseFrameUnbounded()
	case p.matchTokenKind(TokenKindInt):
		return p.parseFrameNumber()
	case p.matchTokenKind(TokenKindLBrace):
		return p.parseFrameParam()
	case p.matchKeyword(KeywordInterval):
		return p.parseFrameInterval()
	default:
		return nil, fmt.Errorf("expected UNBOUNDED, CURRENT ROW, integer, parameter, or interval")
	}
}

func (p *Parser) parseFrameCurrentRow() (Expr, error) {
	currentPos := p.Pos()
	_ = p.lexer.consumeToken()
	if err := p.expectKeyword(KeywordRow); err != nil {
		return nil, err
	}
	rowEnd := p.End()
	return &WindowFrameCurrentRow{
		CurrentPos: currentPos,
		RowEnd:     rowEnd,
	}, nil
}

func (p *Parser) parseFrameUnbounded() (Expr, error) {
	unboundedPos := p.Pos()
	_ = p.lexer.consumeToken()

	direction, err := p.parseFrameDirection()
	if err != nil {
		return nil, err
	}
	return &WindowFrameUnbounded{
		UnboundedPos: unboundedPos,
		Direction:    direction,
	}, nil
}

func (p *Parser) parseFrameNumber() (Expr, error) {
	number, err := p.parseNumber(p.Pos())
	if err != nil {
		return nil, err
	}

	direction, endPos, err := p.parseFrameDirectionWithEnd()
	if err != nil {
		return nil, err
	}
	return &WindowFrameNumber{
		EndPos:    endPos,
		Number:    number,
		Direction: direction,
	}, nil
}

func (p *Parser) parseFrameParam() (Expr, error) {
	queryParam, err := p.parseQueryParam(p.Pos())
	if err != nil {
		return nil, err
	}

	direction, endPos, err := p.parseFrameDirectionWithEnd()
	if err != nil {
		return nil, err
	}
	return &WindowFrameParam{
		Param:     queryParam,
		EndPos:    endPos,
		Direction: direction,
	}, nil
}

func (p *Parser) parseFrameInterval() (Expr, error) {
	intervalExpr, err := p.parseInterval(true)
	if err != nil {
		return nil, err
	}

	direction, endPos, err := p.parseFrameDirectionWithEnd()
	if err != nil {
		return nil, err
	}
	return &WindowFrameExtendExpr{
		Expr:      intervalExpr,
		Direction: direction,
		EndPos:    endPos,
	}, nil
}

func (p *Parser) parseFrameDirection() (string, error) {
	switch {
	case p.matchKeyword(KeywordPreceding), p.matchKeyword(KeywordFollowing):
		direction := p.current().String
		_ = p.lexer.consumeToken()
		return direction, nil
	default:
		return "", fmt.Errorf("expected PRECEDING or FOLLOWING, got %s", p.currentTokenKind())
	}
}

func (p *Parser) parseFrameDirectionWithEnd() (string, Pos, error) {
	if !p.matchKeyword(KeywordPreceding) && !p.matchKeyword(KeywordFollowing) {
		return "", 0, fmt.Errorf("expected PRECEDING or FOLLOWING, got %s", p.currentTokenKind())
	}
	endPos := p.End()
	direction := p.current().String
	_ = p.lexer.consumeToken()
	return direction, endPos, nil
}

func (p *Parser) tryParseWindowClause(pos Pos) (*WindowClause, error) {
	if !p.matchKeyword(KeywordWindow) {
		return nil, nil
	}
	return p.parseWindowClause(pos)
}

func (p *Parser) parseWindowCondition(pos Pos) (*WindowExpr, error) {
	if err := p.expectTokenKind(TokenKindLParen); err != nil {
		return nil, err
	}
	var windowName *Ident
	if p.canParseWindowNameInParens() {
		// canParseWindowNameInParens already disambiguated keyword tokens
		// (e.g. `OVER (order)` vs `OVER (ORDER BY ...)`).
		var err error
		windowName, err = p.parseAnyKeyword()
		if err != nil {
			return nil, err
		}
	}
	partitionBy, err := p.tryParsePartitionByClause(pos)
	if err != nil {
		return nil, err
	}
	orderBy, err := p.tryParseOrderByClause(p.Pos())
	if err != nil {
		return nil, err
	}
	frame, err := p.tryParseWindowFrameClause(p.Pos())
	if err != nil {
		return nil, err
	}
	rightParenPos := p.Pos()
	if err := p.expectTokenKind(TokenKindRParen); err != nil {
		return nil, err
	}
	return &WindowExpr{
		LeftParenPos:  pos,
		RightParenPos: rightParenPos,
		WindowName:    windowName,
		PartitionBy:   partitionBy,
		OrderBy:       orderBy,
		Frame:         frame,
	}, nil
}

func (p *Parser) canParseWindowNameInParens() bool {
	if !p.matchTokenKind(TokenKindIdent, TokenKindKeyword) {
		return false
	}
	if !p.matchTokenKind(TokenKindKeyword) {
		return true
	}

	savedState := p.lexer.saveState()
	defer p.lexer.restoreState(savedState)

	switch {
	case p.matchKeyword(KeywordPartition), p.matchKeyword(KeywordOrder):
		_ = p.lexer.consumeToken()
		return !p.matchKeyword(KeywordBy)
	case p.matchKeyword(KeywordRows), p.matchKeyword(KeywordRange):
		_ = p.lexer.consumeToken()
		return !p.matchKeyword(KeywordBetween) &&
			!p.matchKeyword(KeywordCurrent) &&
			!p.matchKeyword(KeywordUnbounded) &&
			!p.matchTokenKind(TokenKindInt) &&
			!p.matchTokenKind(TokenKindLBrace) &&
			!p.matchKeyword(KeywordInterval)
	default:
		return true
	}
}

func (p *Parser) parseWindowClause(pos Pos) (*WindowClause, error) {
	if err := p.expectKeyword(KeywordWindow); err != nil {
		return nil, err
	}

	windows := make([]*WindowDefinition, 0, 1)
	for {
		// After WINDOW (or a comma) the token can only be a window name, so
		// even reserved keywords are accepted (e.g. `WINDOW order AS (...)`).
		windowName, err := p.parseAnyKeyword()
		if err != nil {
			return nil, err
		}

		asPos := p.Pos()
		if err := p.expectKeyword(KeywordAs); err != nil {
			return nil, err
		}

		condition, err := p.parseWindowCondition(p.Pos())
		if err != nil {
			return nil, err
		}

		windows = append(windows, &WindowDefinition{
			Name:  windowName,
			AsPos: asPos,
			Expr:  condition,
		})

		if token, consumeErr := p.tryConsumeTokenKind(TokenKindComma); consumeErr != nil {
			return nil, consumeErr
		} else if token == nil {
			break
		}
	}

	var endPos Pos
	if len(windows) > 0 {
		endPos = windows[len(windows)-1].End()
	}

	return &WindowClause{
		WindowPos: pos,
		EndPos:    endPos,
		Windows:   windows,
	}, nil
}

func (p *Parser) tryParseHavingClause(pos Pos) (*HavingClause, error) {
	if !p.matchKeyword(KeywordHaving) {
		return nil, nil
	}
	return p.parseHavingClause(pos)
}

func (p *Parser) parseHavingClause(pos Pos) (*HavingClause, error) {
	if err := p.expectKeyword(KeywordHaving); err != nil {
		return nil, err
	}

	expr, err := p.parseColumnsExpr(p.Pos())
	if err != nil {
		return nil, err
	}

	return &HavingClause{
		HavingPos: pos,
		Expr:      expr,
	}, nil
}

func (p *Parser) tryParseQualifyClause(pos Pos) (*QualifyClause, error) {
	if !p.matchKeyword(KeywordQualify) {
		return nil, nil
	}
	return p.parseQualifyClause(pos)
}

func (p *Parser) parseQualifyClause(pos Pos) (*QualifyClause, error) {
	if err := p.expectKeyword(KeywordQualify); err != nil {
		return nil, err
	}

	expr, err := p.parseExpr(p.Pos())
	if err != nil {
		return nil, err
	}

	return &QualifyClause{
		QualifyPos: pos,
		Expr:       expr,
	}, nil
}

func (p *Parser) parseSubQuery(_ Pos) (*SubQuery, error) {

	lparen, consumeErr := p.tryConsumeTokenKind(TokenKindLParen)
	if consumeErr != nil {
		return nil, consumeErr
	}
	hasParen := lparen != nil

	selectQuery, err := p.parseSelectQuery(p.Pos())
	if err != nil {
		return nil, err
	}
	if hasParen {
		if err := p.expectTokenKind(TokenKindRParen); err != nil {
			return nil, err
		}
	}

	return &SubQuery{
		HasParen: hasParen,
		Select:   selectQuery,
	}, nil
}

func (p *Parser) parseSelectQuery(_ Pos) (*SelectQuery, error) {
	if !p.matchKeyword(KeywordSelect) && !p.matchKeyword(KeywordWith) && !p.matchTokenKind(TokenKindLParen) {
		return nil, fmt.Errorf("expected SELECT, WITH or (, got %s", p.currentTokenKind())
	}

	var selectStmt *SelectQuery
	var err error
	if lparen, consumeErr := p.tryConsumeTokenKind(TokenKindLParen); consumeErr != nil {
		return nil, consumeErr
	} else if lparen != nil {
		inner, err := p.parseSelectQuery(p.Pos())
		if err != nil {
			return nil, err
		}

		rparenPos := p.Pos()
		if err := p.expectTokenKind(TokenKindRParen); err != nil {
			return nil, err
		}

		selectStmt = &SelectQuery{
			SelectPos:    lparen.Pos,
			StatementEnd: rparenPos + 1,
			InnerQuery:   inner,
		}

		settings, err := p.tryParseSettingsClause(p.Pos())
		if err != nil {
			return nil, err
		}
		if settings != nil {
			selectStmt.Settings = settings
			selectStmt.StatementEnd = settings.End()
		}

		format, err := p.tryParseFormat(p.Pos())
		if err != nil {
			return nil, err
		}
		if format != nil {
			selectStmt.Format = format
			selectStmt.StatementEnd = format.End()
		}

		// ClickHouse allows a set operator after ')' only when no SETTINGS
		// or FORMAT was consumed: (SELECT 1) SETTINGS a=1 UNION ALL SELECT 2
		// is a syntax error there.
		if settings != nil || format != nil {
			return selectStmt, nil
		}
	} else {
		selectStmt, err = p.parseSelectStmt(p.Pos())
		if err != nil {
			return nil, err
		}
	}

	if err := p.parseSetOperation(selectStmt); err != nil {
		return nil, err
	}

	return selectStmt, nil
}

// parseSetOperation binds a trailing UNION|EXCEPT|INTERSECT to selectStmt.
// The right operand consumes the rest of the chain by recursing into
// parseSelectQuery, so at most one operator is bound per call.
func (p *Parser) parseSetOperation(selectStmt *SelectQuery) error {
	var err error
	switch {
	case p.tryConsumeKeywords(KeywordUnion):
		// ClickHouse rejects a bare UNION unless union_default_mode is set.
		if !p.matchOneOfKeywords(KeywordAll, KeywordDistinct) {
			return fmt.Errorf("expected ALL or DISTINCT, got %s", p.currentTokenKind())
		}
		selectStmt.Union, err = p.parseSetOperand(selectStmt)
	case p.tryConsumeKeywords(KeywordExcept):
		selectStmt.Except, err = p.parseSetOperand(selectStmt)
	case p.tryConsumeKeywords(KeywordIntersect):
		selectStmt.Intersect, err = p.parseSetOperand(selectStmt)
	}
	return err
}

// parseSetOperand parses the optional ALL or DISTINCT and the right operand of a set operator,
// recording the quantifier and StatementEnd on selectStmt.
func (p *Parser) parseSetOperand(selectStmt *SelectQuery) (*SelectQuery, error) {
	switch {
	case p.tryConsumeKeywords(KeywordAll):
		selectStmt.SetQuantifier = SetQuantifierAll
	case p.tryConsumeKeywords(KeywordDistinct):
		selectStmt.SetQuantifier = SetQuantifierDistinct
	}
	operand, err := p.parseSelectQuery(p.Pos())
	if err != nil {
		return nil, err
	}
	selectStmt.StatementEnd = operand.End()
	return operand, nil
}

func (p *Parser) parseSelectStmt(pos Pos) (*SelectQuery, error) { // nolint: funlen
	withClause, err := p.tryParseWithClause(pos)
	if err != nil {
		return nil, err
	}
	if err := p.expectKeyword(KeywordSelect); err != nil {
		return nil, err
	}
	// DISTINCT?
	hasDistinct := p.tryConsumeKeywords(KeywordDistinct)
	distinctOn, err := p.tryParseDistinctOn(p.Pos())
	if err != nil {
		return nil, err
	}

	top, err := p.tryParseTopClause(p.Pos())
	if err != nil {
		return nil, err
	}
	selectItems, err := p.parseSelectItems()
	if err != nil {
		return nil, err
	}
	if len(selectItems) == 0 {
		return nil, fmt.Errorf("expected SELECT expression")
	}

	statementEnd := selectItems[len(selectItems)-1].End()
	from, err := p.tryParseFromClause(p.Pos())
	if err != nil {
		return nil, err
	}

	if from != nil {
		statementEnd = from.End()
	}
	prewhere, err := p.tryParsePrewhereClause(p.Pos())
	if err != nil {
		return nil, err
	}
	if prewhere != nil {
		statementEnd = prewhere.End()
	}
	where, err := p.tryParseWhereClause(p.Pos())
	if err != nil {
		return nil, err
	}
	if where != nil {
		statementEnd = where.End()
	}
	groupBy, err := p.tryParseGroupByClause(p.Pos())
	if err != nil {
		return nil, err
	}
	if groupBy != nil {
		statementEnd = groupBy.End()
	}
	withTotal := false
	if p.tryConsumeKeywords(KeywordWith) {
		// the statement now ends at the TOTALS token; capture its end before
		// expectKeyword consumes it
		totalsEnd := p.End()
		if err := p.expectKeyword(KeywordTotals); err != nil {
			return nil, err
		}
		withTotal = true
		statementEnd = totalsEnd
	}
	having, err := p.tryParseHavingClause(p.Pos())
	if err != nil {
		return nil, err
	}
	if having != nil {
		statementEnd = having.End()
	}
	window, err := p.tryParseWindowClause(p.Pos())
	if err != nil {
		return nil, err
	}
	if window != nil {
		statementEnd = window.End()
	}
	qualify, err := p.tryParseQualifyClause(p.Pos())
	if err != nil {
		return nil, err
	}
	if qualify != nil {
		statementEnd = qualify.End()
	}
	orderBy, err := p.tryParseOrderByClause(p.Pos())
	if err != nil {
		return nil, err
	}
	if orderBy != nil {
		statementEnd = orderBy.End()
	}

	var limitBy *LimitByClause
	var limit *LimitClause
	parsedLimitBy, err := p.tryParseLimitByClause(p.Pos())
	if err != nil {
		return nil, err
	}
	if parsedLimitBy != nil {
		statementEnd = parsedLimitBy.End()
		switch e := parsedLimitBy.(type) {
		case *LimitByClause:
			limitBy = e
			limit, err = p.tryParseLimitAfterLimitByClause(p.Pos())
			if err != nil {
				return nil, err
			}
			if limit != nil {
				statementEnd = limit.End()
			}
		case *LimitClause:
			limit = e
		}
	} else {
		limit, err = p.tryParseLimitClause(p.Pos())
		if err != nil {
			return nil, err
		}
		if limit != nil {
			statementEnd = limit.End()
		}
	}

	settings, err := p.tryParseSettingsClause(p.Pos())
	if err != nil {
		return nil, err
	}
	if settings != nil {
		statementEnd = settings.End()
	}

	format, err := p.tryParseFormat(p.Pos())
	if err != nil {
		return nil, err
	}
	if format != nil {
		statementEnd = format.End()
	}

	return &SelectQuery{
		With:         withClause,
		SelectPos:    pos,
		StatementEnd: statementEnd,
		Top:          top,
		HasDistinct:  hasDistinct,
		DistinctOn:   distinctOn,
		SelectItems:  selectItems,
		From:         from,
		Window:       window,
		Prewhere:     prewhere,
		Where:        where,
		GroupBy:      groupBy,
		Having:       having,
		Qualify:      qualify,
		OrderBy:      orderBy,
		LimitBy:      limitBy,
		Limit:        limit,
		Settings:     settings,
		Format:       format,
		WithTotal:    withTotal,
	}, nil
}

// parseQueryOutput parses what follows a whole SELECT statement: INTO OUTFILE, FORMAT and SETTINGS, where a FORMAT can
// also follow the SETTINGS when there was none before. They belong to the query as a whole, so they are bound to query,
// the first SELECT of its set operations, and not to the last one. A FORMAT that the last SELECT has already read stays
// there, and so does a SETTINGS that follows a ')'.
func (p *Parser) parseQueryOutput(query *SelectQuery) error {
	if err := p.parseQueryOutputClauses(query); err != nil {
		return err
	}
	// The statement would otherwise swallow a second FORMAT.
	if (query.IntoOutfile != nil || query.OutputSettings != nil) && p.matchKeyword(KeywordFormat) {
		return fmt.Errorf("FORMAT is specified twice")
	}
	return nil
}

func (p *Parser) parseQueryOutputClauses(query *SelectQuery) error {
	last := query.lastOperand()
	if last.InnerQuery != nil && last.Settings != nil {
		return nil
	}
	var err error
	format := last.Format
	if format == nil {
		if query.IntoOutfile, err = p.tryParseIntoOutfile(p.Pos()); err != nil || query.IntoOutfile == nil {
			return err
		}
		query.StatementEnd = query.IntoOutfile.End()
		if format, err = p.tryParseFormat(p.Pos()); err != nil {
			return err
		}
		if format != nil {
			query.Format = format
			query.StatementEnd = format.End()
		}
	}
	if query.OutputSettings, err = p.tryParseSettingsClause(p.Pos()); err != nil || query.OutputSettings == nil {
		return err
	}
	query.StatementEnd = query.OutputSettings.End()
	if format != nil {
		return nil
	}
	if query.Format, err = p.tryParseFormat(p.Pos()); err != nil || query.Format == nil {
		return err
	}
	query.StatementEnd = query.Format.End()
	return nil
}

// lastOperand returns the last SELECT of a chain of set operations, which is s when it has none.
func (s *SelectQuery) lastOperand() *SelectQuery {
	for {
		switch {
		case s.Union != nil:
			s = s.Union
		case s.Except != nil:
			s = s.Except
		case s.Intersect != nil:
			s = s.Intersect
		default:
			return s
		}
	}
}
func (p *Parser) parseCTEStmt(pos Pos) (*CTEStmt, error) {
	expr, err := p.parseExpr(pos)
	if err != nil {
		return nil, err
	}
	if err := p.expectKeyword(KeywordAs); err != nil {
		return nil, err
	}
	if token, consumeErr := p.tryConsumeTokenKind(TokenKindLParen); consumeErr != nil {
		return nil, consumeErr
	} else if token != nil {
		selectQuery, err := p.parseSelectQuery(p.Pos())
		if err != nil {
			return nil, err
		}
		if err := p.expectTokenKind(TokenKindRParen); err != nil {
			return nil, err
		}
		return &CTEStmt{
			CTEPos: pos,
			Expr:   expr,
			Alias:  selectQuery,
		}, nil
	}
	// after AS the token can only be an alias name, reserved keyword or not
	name, err := p.parseAnyKeyword()
	if err != nil {
		return nil, err
	}

	return &CTEStmt{
		CTEPos: pos,
		Expr:   expr,
		Alias:  name,
	}, nil
}

func (p *Parser) tryParseSampleClause(pos Pos) (*SampleClause, error) {
	if !p.matchKeyword(KeywordSample) {
		return nil, nil
	}
	return p.parseSampleClause(pos)
}

func (p *Parser) parseSampleClause(pos Pos) (*SampleClause, error) {
	if err := p.expectKeyword(KeywordSample); err != nil {
		return nil, err
	}
	ratio, err := p.parseRatioExpr(p.Pos())
	if err != nil {
		return nil, err
	}

	var offset *RatioExpr
	if p.matchKeyword(KeywordOffset) {
		_ = p.lexer.consumeToken()
		offset, err = p.parseRatioExpr(p.Pos())
		if err != nil {
			return nil, err
		}
	}

	return &SampleClause{
		SamplePos: pos,
		Ratio:     ratio,
		Offset:    offset,
	}, nil
}

// explainsStatement reports whether ClickHouse lets this kind of EXPLAIN explain stmt: AST takes any statement,
// QUERY TREE only a query, and the others a query, CREATE TABLE, INSERT or SYSTEM.
func explainsStatement(explainType string, stmt Expr) bool {
	if strings.EqualFold(explainType, KeywordAst) {
		return true
	}
	switch stmt.(type) {
	case *SelectQuery:
		return true
	case *CreateTable, *InsertStmt, *SystemStmt:
		return explainType != KeywordQuery+" "+KeywordTree
	}
	return false
}

func (p *Parser) parseExplainStmt(pos Pos) (*ExplainStmt, error) {
	if err := p.expectKeyword(KeywordExplain); err != nil {
		return nil, err
	}

	var explainType string
	var transactionEnd Pos
	switch {
	case p.matchKeyword(KeywordSyntax),
		p.matchKeyword(KeywordPipeline),
		p.matchKeyword(KeywordEstimate),
		p.matchKeyword(KeywordAst),
		p.matchKeyword(KeywordPlan):
		explainType = p.current().String
		_ = p.lexer.consumeToken()
	case p.tryConsumeKeywords(KeywordQuery, KeywordTree):
		explainType = KeywordQuery + " " + KeywordTree
	case p.matchKeyword(KeywordCurrent):
		_ = p.lexer.consumeToken()
		transactionEnd = p.End()
		if err := p.expectKeyword(KeywordTransaction); err != nil {
			return nil, err
		}
		explainType = KeywordCurrent + " " + KeywordTransaction
	}

	var options []*SettingExpr
	if p.matchTokenKind(TokenKindIdent) && p.peekTokenKind(TokenKindSingleEQ) {
		var err error
		if options, err = p.parseSettingsList(p.Pos()); err != nil {
			return nil, err
		}
	}

	if transactionEnd != 0 {
		return &ExplainStmt{ExplainPos: pos, TypeEnd: transactionEnd, Type: explainType, Options: options}, nil
	}

	stmt, err := p.parseStmt(p.Pos())
	if err != nil {
		return nil, err
	}
	if !explainsStatement(explainType, stmt) {
		return nil, fmt.Errorf("EXPLAIN %s cannot explain this statement", explainType)
	}
	return &ExplainStmt{
		ExplainPos: pos,
		Type:       explainType,
		Options:    options,
		Statement:  stmt,
	}, nil
}
