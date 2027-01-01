package parser

import (
	"fmt"
	"strings"
)

func (p *Parser) tryParseColumnComment(pos Pos) (*StringLiteral, error) {
	if !p.tryConsumeKeywords(KeywordComment) {
		return nil, nil // nolint
	}
	return p.parseString(pos)
}

func (p *Parser) getNextPrecedence() int {
	if p.current() == nil || (p.current().Kind == TokenKindIdent || p.current().Kind == TokenKindString) {
		return PrecedenceUnknown
	}
	if p.matchKeyword(KeywordGlobal) {
		// GLOBAL can instead belong to the next JOIN clause.
		if p.peekJoinAfterLocality() {
			return PrecedenceUnknown
		}
		return operatorPrecedence(TokenKind(KeywordIn))
	}
	if p.matchKeyword(KeywordNot) {
		switch {
		case p.peekKeyword(KeywordBetween):
			return operatorPrecedence(TokenKind(KeywordBetween))
		case p.peekKeyword(KeywordIn), p.peekKeyword(KeywordLike), p.peekKeyword(KeywordIlike):
			return PrecedenceCompare
		}
	}
	return operatorPrecedence(TokenKind(p.current().ToString()))
}

func (p *Parser) parseInfix(expr Expr, precedence int) (Expr, error) {
	switch {
	case p.matchTokenKind(TokenKindSingleEQ), p.matchTokenKind(TokenKindLT), p.matchTokenKind(TokenKindLE),
		p.matchTokenKind(TokenKindGE), p.matchTokenKind(TokenKindGT),
		p.matchTokenKind(TokenKindNE), p.matchTokenKind("<>"),
		p.matchTokenKind(TokenKindMinus), p.matchTokenKind(TokenKindPlus), p.matchTokenKind(TokenKindMul),
		p.matchTokenKind(TokenKindDiv), p.matchTokenKind(TokenKindMod), p.matchTokenKind(TokenKindConcat),
		p.matchKeyword(KeywordIn), p.matchKeyword(KeywordLike),
		p.matchKeyword(KeywordIlike), p.matchKeyword(KeywordRegexp),
		p.matchKeyword(KeywordAnd), p.matchKeyword(KeywordOr),
		p.matchTokenKind(TokenKindDoubleEQ):
		op := p.current().ToString()
		_ = p.lexer.consumeToken()
		rightExpr, err := p.parseSubExpr(p.Pos(), precedence)
		if err != nil {
			return nil, err
		}
		return &BinaryOperation{
			LeftExpr:  expr,
			Operation: TokenKind(op),
			RightExpr: rightExpr,
		}, nil
	case p.matchTokenKind(TokenKindArrow):
		_ = p.lexer.consumeToken()
		// Lambdas are right-associative: `x -> y -> body` is `x -> (y -> body)`,
		// so the body is parsed one level below the arrow's own precedence.
		rightExpr, err := p.parseSubExpr(p.Pos(), precedence-1)
		if err != nil {
			return nil, err
		}
		return &BinaryOperation{
			LeftExpr:  expr,
			Operation: TokenKindArrow,
			RightExpr: rightExpr,
		}, nil
	case p.matchTokenKind(TokenKindDash):
		_ = p.lexer.consumeToken()

		if p.matchTokenKind(TokenKindIdent) && p.current().String == "Tuple" {
			name, err := p.parseIdent()
			if err != nil {
				return nil, err
			}
			if err := p.expectTokenKind(TokenKindLParen); err != nil {
				return nil, err
			}
			// it's a tuple type definition after "::" operator
			rightExpr, err := p.parseNestedType(name, p.Pos())
			if err != nil {
				return nil, err
			}
			return &BinaryOperation{
				LeftExpr:  expr,
				Operation: TokenKindDash,
				RightExpr: rightExpr,
			}, nil
		}

		// The cast target is a type, so postfix access belongs to the cast
		// result rather than to the identifier naming that type.
		var rightExpr Expr
		var err error
		switch {
		case p.matchTokenKind(TokenKindString):
			rightExpr, err = p.parseString(p.Pos())
		case p.peekTokenKind(TokenKindLParen):
			rightExpr, err = p.parseFunctionExpr(p.Pos())
		default:
			rightExpr, err = p.parseIdent()
		}
		if err != nil {
			return nil, err
		}
		return &BinaryOperation{
			LeftExpr:  expr,
			Operation: TokenKindDash,
			RightExpr: rightExpr,
		}, nil
	case p.matchKeyword(KeywordBetween):
		return p.parseBetweenClause(expr, false)
	case p.matchKeyword(KeywordGlobal):
		_ = p.lexer.consumeToken()
		hasNot := p.tryConsumeKeywords(KeywordNot)
		if p.expectKeyword(KeywordIn) != nil {
			return nil, fmt.Errorf("expected IN after GLOBAL, got %s", p.currentTokenString())
		}

		rightExpr, err := p.parseSubExpr(p.Pos(), precedence)
		if err != nil {
			return nil, err
		}

		// GLOBAL IN and GLOBAL NOT IN are the IN operator with the locality (and
		// negation) recorded as flags, so the operator text stays IN and the
		// formatter re-emits the GLOBAL/NOT prefixes from HasGlobal/HasNot rather
		// than baking them into the operator string.
		return &BinaryOperation{
			LeftExpr:  expr,
			Operation: TokenKind(KeywordIn),
			RightExpr: rightExpr,
			HasGlobal: true,
			HasNot:    hasNot,
		}, nil
	case p.matchTokenKind(TokenKindDot):
		_ = p.lexer.consumeToken()
		operation := TokenKindDot
		qualifier, consumeErr := p.tryConsumeTokenKind(TokenKindColon)
		if consumeErr != nil {
			return nil, consumeErr
		}
		hasTypeQualifier := qualifier != nil
		if hasTypeQualifier {
			// Dynamic JSON subcolumns can pin their result type with
			// `.:Type`, for example `json.path.:`Array(JSON)``.
			operation = TokenKindDot + TokenKindColon
		}

		var rightExpr Expr
		var err error
		if hasTypeQualifier || p.matchTokenKind(TokenKindIdent, TokenKindKeyword) {
			// After a dot the token can only be a member name or type
			// qualifier, so even reserved keywords are accepted.
			rightExpr, err = p.parseAnyKeyword()
		} else {
			rightExpr, err = p.parseDecimal(p.Pos())
		}
		if err != nil {
			return nil, err
		}
		return &IndexOperation{
			Object:    expr,
			Operation: operation,
			Index:     rightExpr,
		}, nil
	case p.matchKeyword(KeywordNot):
		_ = p.lexer.consumeToken()
		if p.matchKeyword(KeywordBetween) {
			return p.parseBetweenClause(expr, true)
		}
		switch {
		case p.matchKeyword(KeywordIn):
		case p.matchKeyword(KeywordLike):
		case p.matchKeyword(KeywordIlike):
		default:
			return nil, fmt.Errorf("expected IN, LIKE, ILIKE or BETWEEN after NOT, got %s", p.currentTokenKind())
		}
		op := p.current().ToString()
		_ = p.lexer.consumeToken()
		rightExpr, err := p.parseSubExpr(p.Pos(), precedence)
		if err != nil {
			return nil, err
		}
		return &BinaryOperation{
			LeftExpr:  expr,
			Operation: TokenKind("NOT " + op),
			RightExpr: rightExpr,
		}, nil
	case p.matchTokenKind(TokenKindLBracket):
		params, err := p.parseArrayParams(p.Pos())
		if err != nil {
			return nil, err
		}
		return &ObjectParams{
			Object: expr,
			Params: params,
		}, nil
	case p.matchTokenKind(TokenKindQuestionMark):
		return p.parseTernaryExpr(expr)
	case p.matchKeyword(KeywordIs):
		isPos := p.Pos()
		_ = p.lexer.consumeToken()
		isNotNull := p.tryConsumeKeywords(KeywordNot)
		// the expression ends at the NULL keyword; capture its end before
		// expectKeyword consumes it
		nullEnd := p.End()
		if err := p.expectKeyword(KeywordNull); err != nil {
			return nil, err
		}
		if isNotNull {
			return &IsNotNullExpr{
				IsPos:   isPos,
				NullEnd: nullEnd,
				Expr:    expr,
			}, nil
		}
		return &IsNullExpr{
			IsPos:   isPos,
			NullEnd: nullEnd,
			Expr:    expr,
		}, nil
	default:
		return nil, fmt.Errorf("unexpected token kind: %s", p.currentTokenKind())
	}
}

func (p *Parser) parseExpr(pos Pos) (Expr, error) {
	return p.parseSubExpr(pos, PrecedenceUnknown)
}

func (p *Parser) parseSubExpr(pos Pos, precedence int) (Expr, error) {
	expr, err := p.parseUnaryExpr(pos)
	if err != nil {
		return nil, err
	}

	return p.parseInfixLoop(expr, precedence)
}

// parseInfixLoop folds binary operators into expr while the next operator
// binds tighter than precedence; it stops at once on tokens that are no
// operator at all, such as ',' or ')'.
//
// The guard tests the lookahead token, not just the input offset: isEOF only
// reports that no input text is left to lex, which is already true while the
// final token sits unconsumed in p.current(). Stopping on isEOF alone dropped
// a trailing operator instead of reporting its missing operand, so `SELECT a +`
// left the '+' for the statement parser to reject as unexpected trailing input,
// and `SELECT a GLOBAL` silently read the operator as an implicit alias.
func (p *Parser) parseInfixLoop(expr Expr, precedence int) (Expr, error) {
	for !p.lexer.isEOF() || p.current() != nil {
		nextPrecedence := p.getNextPrecedence()
		if nextPrecedence <= precedence {
			return expr, nil
		}
		// parse binary operation
		var err error
		expr, err = p.parseInfix(expr, nextPrecedence)
		if err != nil {
			return nil, err
		}
	}
	return expr, nil
}

func (p *Parser) parseTernaryExpr(condition Expr) (*TernaryOperation, error) {
	if err := p.expectTokenKind(TokenKindQuestionMark); err != nil {
		return nil, err
	}
	trueExpr, err := p.parseExpr(p.Pos())
	if err != nil {
		return nil, err
	}
	if err := p.expectTokenKind(TokenKindColon); err != nil {
		return nil, err
	}
	falseExpr, err := p.parseExpr(p.Pos())
	if err != nil {
		return nil, err
	}
	return &TernaryOperation{
		Condition: condition,
		TrueExpr:  trueExpr,
		FalseExpr: falseExpr,
	}, nil
}

func (p *Parser) parseExtractFrom(ident *Ident) (*IntervalFrom, error) {
	fromPos := p.Pos()
	if err := p.expectKeyword(KeywordFrom); err != nil {
		return nil, err
	}

	expr, err := p.parseExpr(p.Pos())
	if err != nil {
		return nil, err
	}
	return &IntervalFrom{
		Interval: ident,
		FromPos:  fromPos,
		FromExpr: expr,
	}, nil
}

func (p *Parser) parseColumnExtractExpr(pos Pos) (*ExtractExpr, error) {
	if err := p.expectKeyword(KeywordExtract); err != nil {
		return nil, err
	}
	if err := p.expectTokenKind(TokenKindLParen); err != nil {
		return nil, err
	}

	parameters := make([]Expr, 0)
	for !p.lexer.isEOF() {
		expr, err := p.parseExpr(p.Pos())
		if err != nil {
			return nil, err
		}

		var param Expr
		if ident, ok := expr.(*Ident); ok {
			if _, isUnit := canonicalIntervalUnit(ident.Name); isUnit && p.matchKeyword(KeywordFrom) {
				param, err = p.parseExtractFrom(ident)
				if err != nil {
					return nil, err
				}
				parameters = append(parameters, param)
			} else {
				parameters = append(parameters, expr)
			}
		} else {
			parameters = append(parameters, expr)
		}

		if token, consumeErr := p.tryConsumeTokenKind(TokenKindComma); consumeErr != nil {
			return nil, consumeErr
		} else if token == nil {
			break
		}
	}

	if len(parameters) == 0 {
		return nil, fmt.Errorf("EXTRACT requires at least one parameter")
	}

	extractEnd := p.Pos()
	if err := p.expectTokenKind(TokenKindRParen); err != nil {
		return nil, err
	}
	return &ExtractExpr{
		ExtractPos: pos,
		ExtractEnd: extractEnd,
		Parameters: parameters,
	}, nil
}

func (p *Parser) parseUnaryExpr(pos Pos) (Expr, error) {
	op := p.current()
	var expr Expr
	var err error
	switch {
	case p.matchTokenKind(TokenKindPlus),
		p.matchTokenKind(TokenKindMinus):
		_ = p.lexer.consumeToken()
		expr, err = p.parseSubExpr(p.Pos(), PrecedenceMulDivMod)
	case p.matchKeyword(KeywordNot):
		_ = p.lexer.consumeToken()
		// Prefix NOT binds looser than comparisons: `NOT a = b` negates the
		// whole comparison, so the operand is parsed at NOT's own precedence
		// instead of stopping at the primary expression.
		expr, err = p.parseSubExpr(p.Pos(), PrecedenceNot)
	default:
		return p.parseColumnExpr(pos)
	}
	if err != nil {
		return nil, err
	}

	return &UnaryExpr{
		UnaryPos: pos,
		Kind:     TokenKind(op.ToString()),
		Expr:     expr,
	}, nil

}

func (p *Parser) peekTokenKind(kind TokenKind) bool {
	if p.lexer.isEOF() {
		return false
	}
	token, err := p.lexer.peekToken()
	if err != nil || token == nil {
		return false
	}
	return token.Kind == kind
}

func (p *Parser) peekKeyword(keyword string) bool {
	if p.lexer.isEOF() {
		return false
	}
	token, err := p.lexer.peekToken()
	if err != nil || token == nil {
		return false
	}
	return token.Kind == TokenKindKeyword && strings.EqualFold(token.String, keyword)
}

// clauseStarterKeywords lists the keywords that begin a clause following the
// SELECT item list. Single source of truth used by both the terminator check
// (current-token) and the lookahead check (peek), so they cannot drift.
var clauseStarterKeywords = []string{
	KeywordFrom, KeywordWhere, KeywordPrewhere, KeywordGroup,
	KeywordHaving, KeywordWindow, KeywordQualify, KeywordOrder, KeywordLimit,
	KeywordOffset, KeywordSettings, KeywordFormat, KeywordUnion,
	KeywordExcept, KeywordIntersect,
}

// matchClauseStarterKeyword reports whether the current token is one of the
// clause-starter keywords.
func (p *Parser) matchClauseStarterKeyword() bool {
	for _, kw := range clauseStarterKeywords {
		if p.matchKeyword(kw) {
			return true
		}
	}
	return false
}

// peekIsClauseStarterKeyword reports whether the next token is one of the
// clause-starter keywords.
func (p *Parser) peekIsClauseStarterKeyword() bool {
	for _, kw := range clauseStarterKeywords {
		if p.peekKeyword(kw) {
			return true
		}
	}
	return false
}

// peekIsEndOfStatement reports whether the next token is EOF or `;`.
func (p *Parser) peekIsEndOfStatement() bool {
	next, err := p.lexer.peekToken()
	if err != nil {
		return false
	}
	if next == nil {
		return true
	}
	return next.Kind == ";"
}

var expressionContinuationTokenKinds = []TokenKind{
	TokenKindSingleEQ, TokenKindDoubleEQ, TokenKindNE,
	TokenKindLT, TokenKindLE, TokenKindGT, TokenKindGE,
	TokenKindPlus, TokenKindMinus, TokenKindMul, TokenKindDiv, TokenKindMod,
	TokenKindConcat, TokenKindDash,
	TokenKindRParen, TokenKindRBracket,
}

var expressionContinuationKeywords = []string{
	KeywordAnd, KeywordOr, KeywordNot, KeywordIn, KeywordLike, KeywordIlike,
	KeywordBetween, KeywordIs, KeywordThen, KeywordElse, KeywordEnd,
}

func (p *Parser) peekIsExpressionContinuation() bool {
	for _, kind := range expressionContinuationTokenKinds {
		if p.peekTokenKind(kind) {
			return true
		}
	}
	for _, keyword := range expressionContinuationKeywords {
		if p.peekKeyword(keyword) {
			return true
		}
	}
	return false
}

// keywordIsSelectItemIdentifier reports whether the current keyword token is
// being used as a bare column-reference identifier inside a SELECT projection
// rather than starting a clause/expression. This is true when the next token
// is `,`, `AS`, or another clause-starter keyword — any of which prove the
// current keyword cannot legally begin a clause or expression (clause/expr
// starters always require a value/expression next, never another
// clause-starter or a list separator).
//
// ClickHouse server accepts essentially every reserved word as a bare column
// name in a projection; matching that behavior here lets the parser handle
// queries like `SELECT a, limit FROM t` or `SELECT a, from, b FROM t`
// without backtick escaping. Backticked identifiers are tokenized as
// TokenKindIdent (not TokenKindKeyword), so trailing-comma handling for
// keyword-named tables — e.g. `SELECT count(*), FROM `limit“ — is preserved.
//
// End-of-statement (EOF or `;`) is intentionally NOT included here. It's a
// valid disambiguator only in expression position (the current keyword IS
// the projection expression), not in terminator/alias position (where a
// trailing clause-starter keyword like `FROM` at EOF must still be treated
// as a terminator, not a no-AS alias). parseColumnExpr applies the eos
// disambiguator inline.
func (p *Parser) keywordIsSelectItemIdentifier() bool {
	if !p.matchTokenKind(TokenKindKeyword) {
		return false
	}
	return p.peekTokenKind(TokenKindComma) ||
		p.peekKeyword(KeywordAs) ||
		p.peekIsClauseStarterKeyword() ||
		p.peekIsExpressionContinuation()
}

// isSelectItemTerminatorKeyword checks whether the current token is a keyword
// that begins a clause following the SELECT item list. When true, we should
// not treat the keyword itself as a bare alias.
func (p *Parser) isSelectItemTerminatorKeyword() bool {
	// FORMAT followed by '(' is a scalar function in the next SELECT item,
	// not the output FORMAT clause. The latter takes a format name.
	if p.matchKeyword(KeywordFormat) && p.peekTokenKind(TokenKindLParen) {
		return false
	}
	if p.keywordIsSelectItemIdentifier() {
		return false
	}
	// The QUALIFY clause needs an expression, so a qualify that ends the
	// statement is a column of that name: `SELECT a, qualify`.
	if p.matchKeyword(KeywordQualify) && p.peekIsEndOfStatement() {
		return false
	}
	return p.matchClauseStarterKeyword()
}

// isIntervalBeforeSign reports whether the current token is INTERVAL and the
// next one is '-' or '+'.
func (p *Parser) isIntervalBeforeSign() bool {
	return p.matchKeyword(KeywordInterval) &&
		(p.peekTokenKind(TokenKindMinus) || p.peekTokenKind(TokenKindPlus))
}

func (p *Parser) parseColumnExpr(pos Pos) (Expr, error) { //nolint:funlen
	// A keyword followed by a dot is unambiguously the left side of a
	// qualified column reference, even when it is otherwise reserved (for
	// example, `kill.item_id`). INTERVAL must reach its dedicated parser
	// first because a dot can also start its numeric operand.
	if !p.matchKeyword(KeywordInterval) &&
		p.matchTokenKind(TokenKindKeyword) && p.peekTokenKind(TokenKindDot) {
		return p.parseIdentOrFunction(pos)
	}

	// Parse the keyword as an identifier if it is followed by `,`, `AS`,
	// another clause-starter keyword, or end-of-statement (EOF or `;`).
	// ClickHouse accepts most reserved words as bare column names in
	// projections (e.g. `SELECT 1 AS interval GROUP BY interval`,
	// `SELECT a, case FROM t`, `SELECT case`); a clause/expression starter
	// always requires a value/expression next, so the lookahead unambiguously
	// identifies these as identifier uses. The end-of-statement disambiguator
	// is only valid in expression position, so it's applied inline here
	// rather than in keywordIsSelectItemIdentifier (which is shared with the
	// terminator/alias check).
	//
	// INTERVAL before a sign is the exception: `INTERVAL -1 DAY` and
	// `interval - 1` look the same up to the unit, so the INTERVAL case below
	// has to tell them apart.
	if !p.isIntervalBeforeSign() &&
		(p.keywordIsSelectItemIdentifier() ||
			(p.matchTokenKind(TokenKindKeyword) &&
				(p.peekIsEndOfStatement() || p.peekIsExpressionContinuation()))) {
		return p.parseAnyKeyword()
	}
	switch {
	case p.matchKeyword(KeywordInterval):
		// ClickHouse also accepts an unquoted `interval` as a column name
		// (e.g. `WHERE interval > 1`), and no fixed lookahead separates the
		// two readings: `INTERVAL a + b DAY` only reveals the operator use at
		// the unit, four tokens out. Try the operator reading first and fall
		// back to the identifier when it fails. Restoring the lexer cursor
		// retries the syntax; lexical failures remain fatal for the input.
		// The outcome at a position never changes, so memoizing failures is sound.
		// Retrying each position at most once is what keeps repeated interval
		// columns (`SELECT interval + interval + ...`) from backtracking
		// exponentially: a failed attempt reparses its whole suffix, retrying
		// every later INTERVAL inside it.
		intervalPos := p.Pos()
		if _, failed := p.failedIntervalOffsets[intervalPos]; failed {
			return p.parseAnyKeyword()
		}

		savedState := p.lexer.saveState()
		interval, err := p.parseInterval(true)
		if err != nil {
			if p.failedIntervalOffsets == nil {
				p.failedIntervalOffsets = make(map[Pos]struct{})
			}
			p.failedIntervalOffsets[intervalPos] = struct{}{}

			p.lexer.restoreState(savedState)
			return p.parseAnyKeyword()
		}

		return interval, nil
	case p.matchKeyword(KeywordDate), p.matchKeyword(KeywordTimestamp):
		nextToken, err := p.lexer.peekToken()
		if err != nil {
			return nil, err
		}
		if nextToken != nil && nextToken.Kind == TokenKindString {
			typePos := p.Pos()
			typeName := strings.ToUpper(p.current().String)
			_ = p.lexer.consumeToken()
			value, err := p.parseString(p.Pos())
			if err != nil {
				return nil, err
			}
			return &TypedStringLiteral{TypePos: typePos, Type: TypedStringType(typeName), Value: value}, nil
		}
		return p.parseIdentOrFunction(pos)
	case p.matchKeyword(KeywordCast):
		return p.parseColumnCastExpr(pos)
	case p.matchKeyword(KeywordCase):
		return p.parseColumnCaseExpr(pos)
	case p.matchKeyword(KeywordSelect):
		return p.parseSelectQuery(pos)
	case p.matchKeyword(KeywordExtract):
		return p.parseColumnExtractExpr(pos)
	case p.matchTokenKind(TokenKindIdent):
		return p.parseIdentOrFunction(pos)
	case p.matchTokenKind(TokenKindKeyword) && p.peekTokenKind(TokenKindLParen):
		// Reserved operator keywords stay callable as ordinary functions when
		// followed by '(': and(a, b), or(a, b), in(x, set), like(s, pat), ...
		// Keywords with dedicated syntax (CAST, CASE, EXTRACT, INTERVAL, ...)
		// are handled by their own cases above.
		return p.parseIdentOrFunction(pos)
	case p.matchTokenKind(TokenKindString): // string literal
		return p.parseString(pos)
	case p.matchTokenKind(TokenKindInt),
		p.matchTokenKind(TokenKindFloat): // number literal
		return p.parseNumber(pos)
	case p.matchTokenKind(TokenKindLParen):
		if peek, _ := p.lexer.peekToken(); peek != nil {
			if peek.Kind == TokenKindKeyword && strings.EqualFold(peek.String, KeywordSelect) {
				return p.parseSubQuery(pos)
			}
		}
		return p.parseFunctionParams(p.Pos())
	case p.matchTokenKind("*"):
		return p.parseColumnStar(p.Pos())
	case p.matchTokenKind(TokenKindLBracket):
		return p.parseArrayParams(p.Pos())
	case p.matchTokenKind(TokenKindLBrace):
		// The map literal string also starts with '{', so we need to check the next token
		// to determine if it is a map literal or a query param.
		// Treat both identifiers and keywords as identifier-like for placeholders.
		// parseIdent accepts keywords-as-ident, so this is safe.
		if p.peekTokenKind(TokenKindIdent) || p.peekTokenKind(TokenKindKeyword) {
			return p.parseQueryParam(p.Pos())
		}
		return p.parseMapLiteral(p.Pos())
	case p.matchTokenKind(TokenKindDot):
		return p.parseNumber(p.Pos())
	case p.matchTokenKind(TokenKindQuestionMark):
		// Placeholder `?`
		curToken := p.current()
		_ = p.lexer.consumeToken()
		return &PlaceHolder{
			PlaceholderPos: curToken.Pos,
			PlaceHolderEnd: curToken.End,
			Type:           string(TokenKindQuestionMark),
		}, nil
	default:
		return nil, fmt.Errorf("unexpected token kind: %s", p.currentTokenKind())
	}
}

func (p *Parser) parseColumnCastExpr(pos Pos) (Expr, error) {
	if err := p.expectKeyword(KeywordCast); err != nil {
		return nil, err
	}

	if err := p.expectTokenKind(TokenKindLParen); err != nil {
		return nil, err
	}

	columnExpr, err := p.parseExpr(p.Pos())
	if err != nil {
		return nil, err
	}

	var separator string
	asPos := p.Pos()
	switch {
	// CAST(x, T) and CAST(x AS T) are equivalent
	case p.matchKeyword(KeywordAs), p.matchTokenKind(","):
		separator = p.current().String
		_ = p.lexer.consumeToken()
	default:
		return nil, fmt.Errorf("expected AS or , but got %s", p.currentTokenKind())
	}

	var asColumnType Expr
	// CAST(1 AS 'Float') or CAST(1 AS Float) are equivalent
	if p.matchTokenKind(TokenKindString) {
		asColumnType, err = p.parseString(p.Pos())
	} else {
		asColumnType, err = p.parseColumnType(p.Pos())
	}
	if err != nil {
		return nil, err
	}

	if err := p.expectTokenKind(TokenKindRParen); err != nil {
		return nil, err
	}

	return &CastExpr{
		CastPos:   pos,
		AsPos:     asPos,
		Separator: separator,
		Expr:      columnExpr,
		AsType:    asColumnType,
	}, nil
}

func (p *Parser) parseColumnExprListWithLParen(pos Pos) (*ColumnExprList, error) {
	return p.parseColumnExprListWithTerm(TokenKindRParen, pos)
}

func (p *Parser) parseColumnExprListWithSquareBracket(pos Pos) (*ColumnExprList, error) {
	return p.parseColumnExprListWithTerm(TokenKindRBracket, pos)
}

func (p *Parser) parseColumnExprList(pos Pos) (*ColumnExprList, error) {
	return p.parseColumnExprListWithTerm("", pos)
}

func (p *Parser) parseColumnExprListWithTerm(term TokenKind, pos Pos) (*ColumnExprList, error) {
	columnExprList := &ColumnExprList{
		ListPos: pos,
		ListEnd: pos,
	}
	columnExprList.HasDistinct = p.tryConsumeKeywords(KeywordDistinct)
	columnList := make([]Expr, 0)
	for !p.lexer.isEOF() || p.current() != nil {
		if term != "" && p.matchTokenKind(term) {
			// Only a comma leads back here with an item already parsed.
			columnExprList.HasTrailingComma = len(columnList) == 1
			break
		}
		columnExpr, err := p.parseColumnsExpr(p.Pos())
		if err != nil {
			return nil, err
		}
		if columnExpr == nil {
			break
		}
		columnList = append(columnList, columnExpr)
		if token, consumeErr := p.tryConsumeTokenKind(TokenKindComma); consumeErr != nil {
			return nil, consumeErr
		} else if token == nil {
			break
		}
	}
	columnExprList.Items = columnList
	if len(columnList) > 0 {
		columnExprList.ListEnd = columnList[len(columnList)-1].End()
	}
	return columnExprList, nil
}

func (p *Parser) parseSelectItems() ([]*SelectItem, error) {
	selectItems := make([]*SelectItem, 0)
	for !p.lexer.isEOF() || p.current() != nil {
		selectItem, err := p.parseSelectItem()
		if err != nil {
			return nil, err
		}
		if selectItem == nil {
			break
		}
		selectItems = append(selectItems, selectItem)
		if token, consumeErr := p.tryConsumeTokenKind(TokenKindComma); consumeErr != nil {
			return nil, consumeErr
		} else if token == nil {
			break
		}
		if p.isSelectItemTerminatorKeyword() {
			break
		}
	}
	return selectItems, nil
}

func (p *Parser) parseInterval(requireKeyword bool) (*IntervalExpr, error) {
	var intervalPos Pos
	if requireKeyword {
		intervalPos = p.Pos()
		if err := p.expectKeyword(KeywordInterval); err != nil {
			return nil, err
		}
	}
	startsWithString := requireKeyword && p.matchTokenKind(TokenKindString)
	savedState := p.lexer.saveState()
	expr, err := p.parseExpr(p.Pos())
	if err == nil {
		var interval *IntervalExpr
		if interval, err = p.parseIntervalUnit(intervalPos, expr); err == nil {
			return interval, nil
		}
	}
	// INTERVAL '1 day' carries its unit in the string. It is read only when the string has no unit after it,
	// as ClickHouse does: INTERVAL '1' + 2 DAY is a value.
	if startsWithString {
		p.lexer.restoreState(savedState)
		if str, strErr := p.parseString(p.Pos()); strErr == nil && isIntervalString(str.Literal) {
			return &IntervalExpr{IntervalPos: intervalPos, Expr: str}, nil
		}
	}
	return nil, err
}

// isIntervalString reports whether s is what INTERVAL '...' takes: one or more pairs of a number and an interval unit,
// as in '1 day 2 hours'.
func isIntervalString(s string) bool {
	fields := strings.Fields(s)
	if len(fields) == 0 || len(fields)%2 != 0 {
		return false
	}
	for i := 0; i < len(fields); i += 2 {
		if !isIntervalNumber(fields[i]) {
			return false
		}
		if _, ok := canonicalIntervalUnit(fields[i+1]); !ok {
			return false
		}
	}
	return true
}

// isIntervalNumber reports whether s is a single number token, with an optional sign.
func isIntervalNumber(s string) bool {
	if s != "" && (s[0] == '+' || s[0] == '-') {
		s = s[1:]
	}
	if s == "" || !IsDigit(s[0]) {
		return false
	}
	lexer := NewLexer(s)
	if err := lexer.consumeToken(); err != nil || lexer.currentToken == nil {
		return false
	}
	kind := lexer.currentToken.Kind
	return (kind == TokenKindInt || kind == TokenKindFloat) && lexer.isEOF()
}

func (p *Parser) parseIntervalUnit(intervalPos Pos, expr Expr) (*IntervalExpr, error) {
	// The unit is read as any keyword rather than a bare identifier: most of the
	// spellings ClickHouse accepts (MINUTES, SECOND, MS, SQL_TSI_YEAR...) are
	// keywords to the lexer, and the accepted set is decided by
	// canonicalIntervalUnit below, not by the token kind.
	unit, err := p.parseAnyKeyword()
	if err != nil {
		return nil, err
	}
	if _, ok := canonicalIntervalUnit(unit.Name); !ok {
		return nil, fmt.Errorf("unknown interval type: %q", unit.Name)
	}
	return &IntervalExpr{
		IntervalPos: intervalPos,
		Expr:        expr,
		Unit:        unit,
	}, nil
}

func (p *Parser) parseFunctionExpr(_ Pos) (*FunctionExpr, error) {
	// parse function name; callers gate entry (select-item modifiers match
	// EXCEPT/APPLY/REPLACE first, INSERT INTO FUNCTION follows the FUNCTION
	// keyword), so even reserved keywords are valid names here.
	name, err := p.parseAnyKeyword()
	if err != nil {
		return nil, err
	}
	// parse function params
	params, err := p.parseFunctionParams(p.Pos())
	if err != nil {
		return nil, err
	}
	return &FunctionExpr{
		Name:   name,
		Params: params,
	}, nil
}

func (p *Parser) parseColumnArgList(pos Pos) (*ColumnArgList, error) {
	if err := p.expectTokenKind(TokenKindLParen); err != nil {
		return nil, err
	}
	distinct := p.tryConsumeKeywords(KeywordDistinct)

	var items []Expr
	for !p.lexer.isEOF() && !p.matchTokenKind(TokenKindRParen) {
		item, err := p.parseExpr(p.Pos())
		if err != nil {
			return nil, err
		}
		items = append(items, item)
		if token, consumeErr := p.tryConsumeTokenKind(TokenKindComma); consumeErr != nil {
			return nil, consumeErr
		} else if token == nil {
			break
		}
	}
	rightParenPos := p.Pos()
	if err := p.expectTokenKind(TokenKindRParen); err != nil {
		return nil, err
	}
	return &ColumnArgList{
		LeftParenPos:  pos,
		RightParenPos: rightParenPos,
		Distinct:      distinct,
		Items:         items,
	}, nil
}

// keywordArgForm is a function's keyword-separated argument syntax, e.g.
// `trim(BOTH ' ' FROM s)`. These keywords are matched only inside such an
// argument list, never in getNextPrecedence: FROM also starts a clause, so
// giving it a precedence would make `SELECT x FROM t` one expression.
type keywordArgForm struct {
	Modifiers          []string
	RequireModifier    bool
	Separators         []string // stand in for a comma, in this order
	RequiredSeparators int
	ClosedKeywordForm  bool // the keyword form may not be mixed with commas
	MaxSlots           int  // argument limit once a separator keyword is used
}

var keywordArgFunctions = map[string]keywordArgForm{
	KeywordTrim: {
		Modifiers:          []string{KeywordBoth, KeywordLeading, KeywordTrailing},
		RequireModifier:    true,
		Separators:         []string{KeywordFrom},
		RequiredSeparators: 1,
	},
	KeywordSubstring: {
		Separators:         []string{KeywordFrom, KeywordFor},
		RequiredSeparators: 1,
		MaxSlots:           3,
	},
	KeywordOverlay: {
		Separators:         []string{KeywordPlacing, KeywordFrom, KeywordFor},
		RequiredSeparators: 2,
		ClosedKeywordForm:  true,
	},
	KeywordOverlayUTF8: {
		Separators:         []string{KeywordPlacing, KeywordFrom, KeywordFor},
		RequiredSeparators: 2,
		ClosedKeywordForm:  true,
	},
}

func (p *Parser) parseKeywordArgItem(form keywordArgForm, slot int, allowSeparators bool) (Expr, int, error) {
	expr, hasModifier, err := p.parseKeywordArgModifier(form, slot)
	if err != nil {
		return nil, 0, err
	}

	consumed := 0
	for allowSeparators && slot+consumed < len(form.Separators) &&
		p.matchKeyword(form.Separators[slot+consumed]) {
		operation := TokenKind(p.current().ToString())
		if err := p.lexer.consumeToken(); err != nil {
			return nil, 0, err
		}

		rightExpr, err := p.parseExpr(p.Pos())
		if err != nil {
			return nil, 0, err
		}

		expr = &BinaryOperation{
			LeftExpr:  expr,
			Operation: operation,
			RightExpr: rightExpr,
		}
		consumed++
	}

	if !hasModifier && consumed == 0 {
		return expr, 0, nil
	}

	if form.RequireModifier && !hasModifier {
		return nil, 0, fmt.Errorf("expected one of %s before %s",
			strings.Join(form.Modifiers, ", "), form.Separators[0])
	}

	if slot+consumed < form.RequiredSeparators {
		return nil, 0, fmt.Errorf("expected %s", form.Separators[slot+consumed])
	}

	return expr, consumed, nil
}

func (p *Parser) parseKeywordArgModifier(form keywordArgForm, slot int) (Expr, bool, error) {
	if slot != 0 || !p.matchOneOfKeywords(form.Modifiers...) {
		expr, err := p.parseExpr(p.Pos())
		return expr, false, err
	}
	// Only a modifier when an expression follows it; a bare `both` is an identifier.
	if p.peekTokenKind(TokenKindComma) || p.peekTokenKind(TokenKindRParen) {
		expr, err := p.parseExpr(p.Pos())
		return expr, false, err
	}

	unaryPos := p.Pos()
	kind := TokenKind(p.current().ToString())
	if err := p.lexer.consumeToken(); err != nil {
		return nil, false, err
	}

	expr, err := p.parseExpr(p.Pos())
	if err != nil {
		return nil, false, err
	}

	return &UnaryExpr{
		UnaryPos: unaryPos,
		Kind:     kind,
		Expr:     expr,
	}, true, nil
}

func (p *Parser) parseKeywordArgFunctionParams(pos Pos, form keywordArgForm) (*ParamExprList, error) {
	if err := p.expectTokenKind(TokenKindLParen); err != nil {
		return nil, err
	}

	itemsPos := p.Pos()
	hasDistinct := p.tryConsumeKeywords(KeywordDistinct)

	items := make([]Expr, 0)
	// A comma advances the argument slot just as a separator keyword does, so the
	// index runs across the list instead of resetting per item.
	slot := 0
	usedSeparator, usedComma := false, false
	for !p.lexer.isEOF() && !p.matchTokenKind(TokenKindRParen) {
		item, consumed, err := p.parseKeywordArgItem(form, slot, !(form.ClosedKeywordForm && usedComma))
		if err != nil {
			return nil, err
		}

		if consumed > 0 {
			usedSeparator = true
		}
		slot += consumed

		var alias *Ident
		if p.tryConsumeKeywords(KeywordAs) {
			if alias, err = p.parseAnyKeyword(); err != nil {
				return nil, err
			}
		}

		items = append(items, &ColumnExpr{Expr: item, Alias: alias})
		if token, consumeErr := p.tryConsumeTokenKind(TokenKindComma); consumeErr != nil {
			return nil, consumeErr
		} else if token == nil {
			break
		}

		usedComma = true
		slot++

		if usedSeparator && (form.ClosedKeywordForm || (form.MaxSlots > 0 && slot >= form.MaxSlots)) {
			return nil, fmt.Errorf("expected ')', but got ','")
		}
	}

	itemList := &ColumnExprList{
		ListPos:     itemsPos,
		ListEnd:     itemsPos,
		HasDistinct: hasDistinct,
		Items:       items,
	}
	if len(items) > 0 {
		itemList.ListEnd = items[len(items)-1].End()
	}

	rightParenPos := p.Pos()
	if err := p.expectTokenKind(TokenKindRParen); err != nil {
		return nil, err
	}

	paramExprList := &ParamExprList{
		LeftParenPos:  pos,
		RightParenPos: rightParenPos,
		Items:         itemList,
	}
	// Parametric argument lists, as in parseFunctionParams.
	if p.matchTokenKind(TokenKindLParen) {
		columnArgList, err := p.parseColumnArgList(p.Pos())
		if err != nil {
			return nil, err
		}

		paramExprList.ColumnArgList = columnArgList
	}

	return paramExprList, nil
}

func (p *Parser) parseFunctionParams(pos Pos) (*ParamExprList, error) {
	if err := p.expectTokenKind(TokenKindLParen); err != nil {
		return nil, err
	}
	params, err := p.parseColumnExprListWithLParen(p.Pos())
	if err != nil {
		return nil, err
	}
	rightParenPos := p.Pos()
	if err := p.expectTokenKind(TokenKindRParen); err != nil {
		return nil, err
	}
	paramExprList := &ParamExprList{
		LeftParenPos:  pos,
		RightParenPos: rightParenPos,
		Items:         params,
	}

	// For some aggregate functions might support parametric arguments:
	// e.g. QUANTILE(0.5)(x) or QUANTILE(0.5, 0.9)(x).
	// So we need to have a check if there is another argument list with detecting the left bracket.
	if p.matchTokenKind(TokenKindLParen) {
		columnArgList, err := p.parseColumnArgList(p.Pos())
		if err != nil {
			return nil, err
		}
		paramExprList.ColumnArgList = columnArgList
	}
	return paramExprList, nil
}

func (p *Parser) parseMapLiteral(pos Pos) (*MapLiteral, error) {
	if err := p.expectTokenKind(TokenKindLBrace); err != nil {
		return nil, err
	}

	keyValues := make([]KeyValue, 0)
	for !p.lexer.isEOF() && !p.matchTokenKind(TokenKindRBrace) {
		key, err := p.parseString(p.Pos())
		if err != nil {
			return nil, err
		}
		if err := p.expectTokenKind(TokenKindColon); err != nil {
			return nil, err
		}
		value, err := p.parseExpr(p.Pos())
		if err != nil {
			return nil, err
		}
		keyValues = append(keyValues, KeyValue{
			Key:   *key,
			Value: value,
		})
		if token, consumeErr := p.tryConsumeTokenKind(TokenKindComma); consumeErr != nil {
			return nil, consumeErr
		} else if token == nil {
			break
		}
	}
	rightBracePos := p.Pos()
	if err := p.expectTokenKind(TokenKindRBrace); err != nil {
		return nil, err
	}
	return &MapLiteral{
		LBracePos: pos,
		RBracePos: rightBracePos,
		KeyValues: keyValues,
	}, nil
}

func (p *Parser) parseQueryParam(pos Pos) (*QueryParam, error) {
	if err := p.expectTokenKind(TokenKindLBrace); err != nil {
		return nil, err
	}

	// Inside `{name:Type}` the token can only be the parameter name, so even
	// reserved keywords are accepted (e.g. `{end:UInt32}`).
	ident, err := p.parseAnyKeyword()
	if err != nil {
		return nil, err
	}
	if err := p.expectTokenKind(TokenKindColon); err != nil {
		return nil, err
	}
	columnType, err := p.parseColumnType(p.Pos())
	if err != nil {
		return nil, err
	}
	rightBracePos := p.Pos()
	if err := p.expectTokenKind(TokenKindRBrace); err != nil {
		return nil, err
	}
	return &QueryParam{
		LBracePos: pos,
		RBracePos: rightBracePos,
		Name:      ident,
		Type:      columnType,
	}, nil
}

func (p *Parser) parseArrayParams(pos Pos) (*ArrayParamList, error) {
	if err := p.expectTokenKind(TokenKindLBracket); err != nil {
		return nil, err
	}
	params, err := p.parseColumnExprListWithSquareBracket(p.Pos())
	if err != nil {
		return nil, err
	}
	rightBracketPos := p.Pos()
	if err := p.expectTokenKind(TokenKindRBracket); err != nil {
		return nil, err
	}
	return &ArrayParamList{
		LeftBracketPos:  pos,
		RightBracketPos: rightBracketPos,
		Items:           params,
	}, nil
}

func (p *Parser) parseColumnsExpr(pos Pos) (*ColumnExpr, error) {
	expr, err := p.parseExpr(pos)
	if err != nil {
		return nil, err
	}

	var alias *Ident
	if p.tryConsumeKeywords(KeywordAs) {
		// after AS the token can only be an alias name, reserved keyword or not
		alias, err = p.parseAnyKeyword()
		if err != nil {
			return nil, err
		}
	}
	return &ColumnExpr{
		Expr:  expr,
		Alias: alias,
	}, nil
}

// isColumnMatcher reports whether expr is `*`, `t.*` or COLUMNS(...), the items that take EXCEPT as a column
// transformer; after any other item EXCEPT is the set operator.
func isColumnMatcher(expr Expr) bool {
	switch e := expr.(type) {
	case *Ident:
		return e.Name == "*"
	case *NestedIdentifier:
		return e.DotIdent != nil && e.DotIdent.Name == "*"
	case *FunctionExpr:
		return strings.EqualFold(e.Name.Name, KeywordColumns)
	}
	return false
}

func (p *Parser) parseSelectItem() (*SelectItem, error) {
	expr, err := p.parseExpr(p.Pos())
	if err != nil {
		return nil, err
	}

	modifiers := make([]*FunctionExpr, 0)
	for {
		// EXCEPT after an item that is not a column matcher is the set operator, not a modifier of this item.
		if p.matchKeyword(KeywordExcept) && !isColumnMatcher(expr) {
			break
		}
		if p.matchKeyword(KeywordExcept) && !p.peekTokenKind(TokenKindLParen) {
			// ClickHouse also accepts a single column without brackets: `* EXCEPT col`.
			modifier, err := p.parseExceptColumn()
			if err != nil {
				return nil, err
			}
			modifiers = append(modifiers, modifier)
		} else if p.matchKeyword(KeywordExcept) || p.matchKeyword(KeywordApply) || p.matchKeyword(KeywordReplace) {
			modifier, err := p.parseFunctionExpr(p.Pos())
			if err != nil {
				return nil, err
			}
			modifiers = append(modifiers, modifier)
		} else {
			break
		}
	}

	var alias *Ident
	switch {
	case p.tryConsumeKeywords(KeywordAs):
		// `SELECT 1 AS <keyword>` works for any keyword, reserved or not:
		// after AS the token can only be an alias name.
		alias, err = p.parseAnyKeyword()
		if err != nil {
			return nil, err
		}
	case p.matchKeyword(KeywordQualify):
		// QUALIFY after a complete item always starts the clause. The server
		// never reads it as an alias without AS, so the identifier lookahead
		// must not turn `SELECT 1 QUALIFY NOT 0` into an item named qualify.
		alias = nil
	case p.matchTokenKind(TokenKindIdent) && !p.isSelectItemTerminatorKeyword():
		// A bare alias can be a normal identifier or non-reserved keyword; a
		// reserved keyword here starts the next clause (e.g. `SELECT a FROM ...`).
		alias, err = p.parseIdent()
		if err != nil {
			return nil, err
		}
	default:
		alias = nil
	}

	return &SelectItem{
		Expr:      expr,
		Modifiers: modifiers,
		Alias:     alias,
	}, nil
}

// parseExceptColumn parses `EXCEPT col` into the same modifier as `EXCEPT (col)`.
func (p *Parser) parseExceptColumn() (*FunctionExpr, error) {
	name, err := p.parseAnyKeyword()
	if err != nil {
		return nil, err
	}
	column, err := p.parseIdent()
	if err != nil {
		return nil, err
	}
	return &FunctionExpr{
		Name: name,
		Params: &ParamExprList{
			LeftParenPos:  column.Pos(),
			RightParenPos: column.End(),
			Items: &ColumnExprList{
				ListPos: column.Pos(),
				ListEnd: column.End(),
				Items:   []Expr{column},
			},
		},
	}, nil
}

func (p *Parser) parseColumnCaseExpr(pos Pos) (*CaseExpr, error) {
	// CASE expr
	caseExpr := &CaseExpr{CasePos: pos}
	if err := p.expectKeyword(KeywordCase); err != nil {
		return nil, err
	}

	// case expr is optional
	if !p.matchKeyword(KeywordWhen) {
		expr, err := p.parseExpr(p.Pos())
		if err != nil {
			return nil, err
		}
		caseExpr.Expr = expr
	}

	// WHEN expr THEN expr
	whenClauses := make([]*WhenClause, 0)
	for p.matchKeyword(KeywordWhen) {
		whenPos := p.Pos()
		_ = p.lexer.consumeToken()
		whenCondition, err := p.parseExpr(p.Pos())
		if err != nil {
			return nil, err
		}

		thenPos := p.Pos()
		if err := p.expectKeyword(KeywordThen); err != nil {
			return nil, err
		}
		thenCondition, err := p.parseExpr(p.Pos())
		if err != nil {
			return nil, err
		}

		whenClauses = append(whenClauses, &WhenClause{
			WhenPos: whenPos,
			ThenPos: thenPos,
			When:    whenCondition,
			Then:    thenCondition,
		})
	}
	caseExpr.Whens = whenClauses

	// ELSE expr
	elsePos := p.Pos()
	if p.tryConsumeKeywords(KeywordElse) {
		elseExpr, err := p.parseExpr(p.Pos())
		if err != nil {
			return nil, err
		}
		caseExpr.ElsePos = elsePos
		caseExpr.Else = elseExpr
	}

	if err := p.expectKeyword(KeywordEnd); err != nil {
		return nil, err
	}

	return caseExpr, nil
}

func (p *Parser) parseColumnType(_ Pos) (ColumnType, error) {
	ident, err := p.parseIdent()
	if err != nil {
		return nil, err
	}

	return p.parseColumnTypeArgs(ident)
}

func (p *Parser) parseColumnTypeArgs(ident *Ident) (ColumnType, error) { // nolint:funlen
	if lParen, consumeErr := p.tryConsumeTokenKind(TokenKindLParen); consumeErr != nil {
		return nil, consumeErr
	} else if lParen != nil {
		switch {
		case p.matchTokenKind(TokenKindIdent):
			switch {
			case strings.EqualFold(ident.Name, "Nested"):
				return p.parseNestedType(ident, p.Pos())
			case strings.EqualFold(ident.Name, "JSON"):
				return p.parseJSONType(ident, p.Pos())
			case strings.EqualFold(ident.Name, "QBit"):
				return p.parseColumnTypeWithParams(ident, p.Pos())
			case strings.EqualFold(ident.Name, "Tuple"):
				return p.parseNestedType(ident, p.Pos())
			case p.matchNamedTypeParam():
				return p.parseColumnTypeWithNamedParams(ident, lParen.Pos)
			default:
				return p.parseComplexType(ident, p.Pos())
			}
		case p.matchTokenKind(TokenKindKeyword):
			if p.matchNamedTypeParam() {
				return p.parseColumnTypeWithNamedParams(ident, lParen.Pos)
			}
			return nil, fmt.Errorf("unexpected token kind: %v", p.currentTokenKind())
		case p.matchTokenKind(TokenKindString):
			if peekToken, err := p.lexer.peekToken(); err == nil && peekToken.Kind == TokenKindSingleEQ {
				// enum values
				return p.parseEnumType(ident, p.Pos())
			}
			// like Datetime('Asia/Dubai')
			return p.parseColumnTypeWithParams(ident, p.Pos())
		case p.matchTokenKind(TokenKindInt), p.matchTokenKind(TokenKindFloat):
			// fixed size
			return p.parseColumnTypeWithParams(ident, p.Pos())
		case p.matchTokenKind(TokenKindRParen):
			rightParenPos := p.Pos()
			_ = p.lexer.consumeToken()
			return &TypeWithParams{
				Name:          ident,
				LeftParenPos:  lParen.Pos,
				RightParenPos: rightParenPos,
			}, nil
		default:
			return nil, fmt.Errorf("unexpected token kind: %v", p.currentTokenKind())
		}
	}
	return &ScalarType{Name: ident}, nil
}

func (p *Parser) parseColumnPropertyType(_ Pos) (Expr, error) {
	ident, err := p.parseIdent()
	if err != nil {
		return nil, err
	}
	return &PropertyType{
		Name: ident,
	}, nil
}

func (p *Parser) parseComplexType(name *Ident, pos Pos) (*ComplexType, error) {
	subTypes := make([]ColumnType, 0)
	for !p.lexer.isEOF() && !p.matchTokenKind(TokenKindRParen) {
		subExpr, err := p.parseColumnType(p.Pos())
		if err != nil {
			return nil, err
		}
		subTypes = append(subTypes, subExpr)
		if token, consumeErr := p.tryConsumeTokenKind(TokenKindComma); consumeErr != nil {
			return nil, consumeErr
		} else if token == nil {
			break
		}
	}
	rightParenPos := p.Pos()
	if err := p.expectTokenKind(TokenKindRParen); err != nil {
		return nil, err
	}
	return &ComplexType{
		LeftParenPos:  pos,
		RightParenPos: rightParenPos,
		Name:          name,
		Params:        subTypes,
	}, nil
}

func (p *Parser) parseEnumType(name *Ident, pos Pos) (*EnumType, error) {
	enumType := &EnumType{
		Name:    name,
		ListPos: pos,
		Values:  make([]EnumValue, 0),
	}
	for !p.lexer.isEOF() && !p.matchTokenKind(TokenKindRParen) {
		enumValue, err := p.parseEnumValueExpr(p.Pos())
		if err != nil {
			return nil, err
		}
		if enumValue == nil {
			break
		}
		enumType.Values = append(enumType.Values, *enumValue)
		if token, consumeErr := p.tryConsumeTokenKind(TokenKindComma); consumeErr != nil {
			return nil, consumeErr
		} else if token == nil {
			break
		}
	}
	if len(enumType.Values) > 0 {
		enumType.ListEnd = enumType.Values[len(enumType.Values)-1].Value.NumEnd
	}
	if err := p.expectTokenKind(TokenKindRParen); err != nil {
		return nil, err
	}
	return enumType, nil
}

func (p *Parser) parseColumnTypeWithParams(name *Ident, pos Pos) (*TypeWithParams, error) {
	params := make([]Literal, 0)
	param, err := p.parseLiteral(p.Pos())
	if err != nil {
		return nil, err
	}
	params = append(params, param)
	for !p.lexer.isEOF() {
		token, consumeErr := p.tryConsumeTokenKind(TokenKindComma)
		if consumeErr != nil {
			return nil, consumeErr
		}
		if token == nil {
			break
		}
		size, err := p.parseLiteral(p.Pos())
		if err != nil {
			return nil, err
		}
		params = append(params, size)
	}

	rightParenPos := p.Pos()
	if err := p.expectTokenKind(TokenKindRParen); err != nil {
		return nil, err
	}
	return &TypeWithParams{
		Name:          name,
		LeftParenPos:  pos,
		RightParenPos: rightParenPos,
		Params:        params,
	}, nil
}

func (p *Parser) matchNamedTypeParam() bool {
	if !p.matchTokenKind(TokenKindIdent, TokenKindKeyword) {
		return false
	}
	peekToken, err := p.lexer.peekToken()
	return err == nil && peekToken != nil && peekToken.Kind == TokenKindSingleEQ
}

func (p *Parser) parseColumnTypeWithNamedParams(name *Ident, leftParenPos Pos) (*TypeWithNamedParams, error) {
	params := make([]*NamedParameterExpr, 0)
	for !p.lexer.isEOF() {
		paramName, err := p.parseAnyKeyword()
		if err != nil {
			return nil, err
		}
		if err := p.expectTokenKind(TokenKindSingleEQ); err != nil {
			return nil, err
		}
		value, err := p.parseLiteral(p.Pos())
		if err != nil {
			return nil, err
		}
		params = append(params, &NamedParameterExpr{
			NamePos: paramName.NamePos,
			Name:    paramName,
			Value:   value,
		})
		if token, err := p.tryConsumeTokenKind(TokenKindComma); err != nil {
			return nil, err
		} else if token == nil {
			break
		}
	}

	rightParenPos := p.Pos()
	if err := p.expectTokenKind(TokenKindRParen); err != nil {
		return nil, err
	}
	return &TypeWithNamedParams{
		Name:          name,
		LeftParenPos:  leftParenPos,
		RightParenPos: rightParenPos,
		Params:        params,
	}, nil
}

func (p *Parser) parseJSONPath() (*JSONPath, error) {
	idents := make([]*Ident, 0)
	ident, err := p.parseIdent()
	if err != nil {
		return nil, err
	}
	idents = append(idents, ident)

	for !p.lexer.isEOF() {
		token, consumeErr := p.tryConsumeTokenKind(TokenKindDot)
		if consumeErr != nil {
			return nil, consumeErr
		}
		if token == nil {
			break
		}
		ident, err := p.parseAnyKeyword()
		if err != nil {
			return nil, err
		}
		idents = append(idents, ident)
	}
	return &JSONPath{
		Idents: idents,
	}, nil
}

func (p *Parser) parseJSONMaxDynamicOptions(pos Pos) (*JSONOption, error) {
	ident, err := p.parseIdent()
	if err != nil {
		return nil, err
	}

	if err := p.expectTokenKind(TokenKindSingleEQ); err != nil {
		return nil, err
	}

	switch ident.Name {
	case "max_dynamic_types":
		number, err := p.parseNumber(pos)
		if err != nil {
			return nil, err
		}
		return &JSONOption{MaxDynamicTypes: number}, nil
	case "max_dynamic_paths":
		number, err := p.parseNumber(pos)
		if err != nil {
			return nil, err
		}
		return &JSONOption{MaxDynamicPaths: number}, nil
	default:
		return nil, fmt.Errorf("unexpected token kind: %s", p.currentTokenKind())
	}
}

func (p *Parser) parseJSONOption() (*JSONOption, error) {
	switch {
	case p.tryConsumeKeywords(KeywordSkip):
		if p.tryConsumeKeywords(KeywordRegexp) {
			regex, err := p.parseString(p.Pos())
			if err != nil {
				return nil, err
			}
			return &JSONOption{
				SkipRegex: regex,
			}, nil
		}
		jsonPath, err := p.parseJSONPath()
		if err != nil {
			return nil, err
		}
		return &JSONOption{
			SkipPath: jsonPath,
		}, nil
	case p.matchTokenKind(TokenKindIdent):
		// Could be max_dynamic_* option OR a type hint like: a.b String
		// Lookahead to see if there's an '=' following the identifier path (max_dynamic_*)
		// or if it's a path followed by a ColumnType.
		// We'll parse a JSONPath first, then decide.
		// Save lexer state by consuming as path greedily using existing helpers.
		// Try: if single ident and next is '=' -> max_dynamic_*; else treat as path + type

		// Peek next token after current ident without consuming type; we need to
		// attempt to parse as max_dynamic_* first as it's existing behavior for a single ident.
		// To support dotted paths, we need to capture path, then if '=' exists, it's option; otherwise parse type.
		path, err := p.parseJSONPath()
		if err != nil {
			return nil, err
		}
		if token, consumeErr := p.tryConsumeTokenKind(TokenKindSingleEQ); consumeErr != nil {
			return nil, consumeErr
		} else if token != nil {
			// This is a max_dynamic_* option; only valid when path is a single ident of that name
			// Reconstruct handling similar to parseJSONMaxDynamicOptions but we already consumed ident and '='
			// Determine which option based on the first ident name
			if len(path.Idents) != 1 {
				return nil, fmt.Errorf("unexpected token kind: %s", p.currentTokenKind())
			}
			name := path.Idents[0].Name
			switch name {
			case "max_dynamic_types":
				number, err := p.parseNumber(p.Pos())
				if err != nil {
					return nil, err
				}
				return &JSONOption{MaxDynamicTypes: number}, nil
			case "max_dynamic_paths":
				number, err := p.parseNumber(p.Pos())
				if err != nil {
					return nil, err
				}
				return &JSONOption{MaxDynamicPaths: number}, nil
			default:
				return nil, fmt.Errorf("unexpected token kind: %s", p.currentTokenKind())
			}
		}
		// Otherwise, expect a ColumnType as a type hint for the JSON subpath
		colType, err := p.parseColumnType(p.Pos())
		if err != nil {
			return nil, err
		}
		return &JSONOption{Column: &JSONTypeHint{Path: path, Type: colType}}, nil
	default:
		return nil, fmt.Errorf("unexpected token kind: %s", p.currentTokenKind())
	}
}

func (p *Parser) parseJSONType(name *Ident, pos Pos) (*JSONType, error) {
	if p.matchTokenKind(TokenKindLParen) {
		return &JSONType{Name: name}, nil
	}

	options := make([]*JSONOption, 0)
	for !p.lexer.isEOF() && !p.matchTokenKind(TokenKindRParen) {
		option, err := p.parseJSONOption()
		if err != nil {
			return nil, err
		}
		options = append(options, option)
		if token, consumeErr := p.tryConsumeTokenKind(","); consumeErr != nil {
			return nil, consumeErr
		} else if token == nil {
			break
		}
	}

	rightParenPos := p.Pos()
	if err := p.expectTokenKind(TokenKindRParen); err != nil {
		return nil, err
	}
	return &JSONType{
		Name: name,
		Options: &JSONOptions{
			LParen: pos,
			RParen: rightParenPos,
			Items:  options,
		},
	}, nil
}

func (p *Parser) parseNestedType(name *Ident, pos Pos) (*NestedType, error) {
	columns, err := p.parseNestedTypeFields()
	if err != nil {
		return nil, err
	}

	rightParenPos := p.Pos()
	if err := p.expectTokenKind(TokenKindRParen); err != nil {
		return nil, err
	}
	return &NestedType{
		LeftParenPos:  pos,
		RightParenPos: rightParenPos,
		Name:          name,
		Columns:       columns,
	}, nil
}

func (p *Parser) parseNestedTypeFields() ([]Expr, error) {
	switch {
	case p.lexer.isEOF() || p.matchTokenKind(TokenKindRParen):
		// Cases like `Tuple()`
		return []Expr{}, nil
	case p.matchTokenKind(TokenKindIdent):
		ident, err := p.parseIdent()
		if err != nil {
			return nil, err
		}

		if p.matchTokenKind(TokenKindIdent) {
			// Cases like `Tuple(a Int, b String)` or `Nested(a Int, b String)`
			return p.parseNestedTypeFieldsWithNames(ident)
		}

		// Cases like `Tuple(Int, String)`
		return p.parseNestedTypeFieldsWithoutNames(ident)
	default:
		return nil, fmt.Errorf("unexpected token kind: %s", p.currentTokenKind())
	}
}

func (p *Parser) parseNestedTypeFieldsWithNames(columnName *Ident) ([]Expr, error) {
	columns := make([]Expr, 0)

	columnType, err := p.parseColumnType(p.Pos())
	if err != nil {
		return nil, err
	}

	columns = append(columns, &ColumnDef{
		NamePos: columnName.Pos(),
		Name: &NestedIdentifier{
			Ident: columnName,
		},
		Type:      columnType,
		ColumnEnd: columnType.End(),
	})

	if token, consumeErr := p.tryConsumeTokenKind(TokenKindComma); consumeErr != nil {
		return nil, consumeErr
	} else if token == nil {
		return columns, nil
	}

	for !p.lexer.isEOF() && !p.matchTokenKind(TokenKindRParen) {
		column, err := p.parseNestedTypeFieldWithName()
		if err != nil {
			return nil, err
		}
		if column == nil {
			break
		}
		columns = append(columns, column)

		if token, consumeErr := p.tryConsumeTokenKind(TokenKindComma); consumeErr != nil {
			return nil, consumeErr
		} else if token == nil {
			break
		}
	}

	return columns, nil
}

func (p *Parser) parseNestedTypeFieldsWithoutNames(columnType *Ident) ([]Expr, error) {
	columns := make([]Expr, 0)

	column, err := p.parseColumnTypeArgs(columnType)
	if err != nil {
		return nil, err
	}

	columns = append(columns, column)

	if token, consumeErr := p.tryConsumeTokenKind(TokenKindComma); consumeErr != nil {
		return nil, consumeErr
	} else if token == nil {
		return columns, nil
	}

	for !p.lexer.isEOF() && !p.matchTokenKind(TokenKindRParen) {
		column, err := p.parseColumnType(p.Pos())
		if err != nil {
			return nil, err
		}
		if column == nil {
			break
		}
		columns = append(columns, column)

		if token, consumeErr := p.tryConsumeTokenKind(TokenKindComma); consumeErr != nil {
			return nil, consumeErr
		} else if token == nil {
			break
		}
	}

	return columns, nil
}

func (p *Parser) parseNestedTypeFieldWithName() (Expr, error) {
	name, err := p.parseIdent()
	if err != nil {
		return nil, err
	}

	columnType, err := p.parseColumnType(p.Pos())
	if err != nil {
		return nil, err
	}

	return &ColumnDef{
		NamePos: name.Pos(),
		Name: &NestedIdentifier{
			Ident: name,
		},
		Type:      columnType,
		ColumnEnd: columnType.End(),
	}, nil
}

func (p *Parser) tryParseCompressionCodecs(pos Pos) (*CompressionCodec, error) {
	if !p.tryConsumeKeywords(KeywordCodec) {
		return nil, nil // nolint
	}

	if err := p.expectTokenKind(TokenKindLParen); err != nil {
		return nil, err
	}

	// parse codec name
	codecType, err := p.parseIdent()
	if err != nil {
		return nil, err
	}
	// parse DELTA if  CODEC(Delta, ZSTD(1))
	// or CODEC(Delta(9), ZSTD(1)) or CODEC(T64, ZSTD(1))
	var name *Ident
	var typeLevel *NumberLiteral
	switch strings.ToUpper(codecType.Name) {
	case "DELTA", "DOUBLEDELTA", "T64", "GORILLA", "GCD":
		// try parse delta level
		typeLevel, err = p.tryParseCompressionLevel(p.Pos())
		if err != nil {
			return nil, err
		}

		if p.matchTokenKind(TokenKindComma) {
			if err := p.expectTokenKind(TokenKindComma); err != nil {
				return nil, err
			}
			name, err = p.parseIdent()
			if err != nil {
				return nil, err
			}
		}
	case "ZSTD", "LZ4HC", "LH4":
		// For compression codecs, try to parse level
		typeLevel, err = p.tryParseCompressionLevel(p.Pos())
		if err != nil {
			return nil, err
		}
	}

	var level *NumberLiteral
	// TODO: check if the codec name is valid
	if name != nil {
		switch strings.ToUpper(name.Name) {
		case "ZSTD", "LZ4HC", "LH4":
			level, err = p.tryParseCompressionLevel(p.Pos())
			if err != nil {
				return nil, err
			}
		}
	}

	rightParenPos := p.End()
	if err := p.expectTokenKind(TokenKindRParen); err != nil {
		return nil, err
	}

	// If there's only one codec (no second name), store it in Name field instead of Type
	// This handles cases like CODEC(DoubleDelta) or CODEC(ZSTD(1))
	if name == nil {
		return &CompressionCodec{
			CodecPos:      pos,
			RightParenPos: rightParenPos,
			Type:          nil,
			TypeLevel:     nil,
			Name:          codecType,
			Level:         typeLevel,
		}, nil
	}

	// Two codecs: Type is the preprocessing codec, Name is the compression codec
	// e.g., CODEC(DoubleDelta, ZSTD(1))
	return &CompressionCodec{
		CodecPos:      pos,
		RightParenPos: rightParenPos,
		Type:          codecType,
		TypeLevel:     typeLevel,
		Name:          name,
		Level:         level,
	}, nil
}

func (p *Parser) parseEnumValueExpr(pos Pos) (*EnumValue, error) {
	name, err := p.parseString(pos)
	if err != nil {
		return nil, err
	}

	if err := p.expectTokenKind(TokenKindSingleEQ); err != nil {
		return nil, err
	}

	value, err := p.parseNumber(p.Pos())
	if err != nil {
		return nil, err
	}
	return &EnumValue{
		Name:  name,
		Value: value,
	}, nil
}

func (p *Parser) parseColumnStar(pos Pos) (*Ident, error) {
	curToken := p.current()
	if err := p.expectTokenKind("*"); err != nil {
		return nil, err
	}
	return &Ident{
		NamePos: curToken.Pos,
		NameEnd: curToken.End,
		Name:    "*",
	}, nil
}

func (p *Parser) tryParseCompressionLevel(pos Pos) (*NumberLiteral, error) {
	if token, consumeErr := p.tryConsumeTokenKind(TokenKindLParen); consumeErr != nil {
		return nil, consumeErr
	} else if token == nil {
		return nil, nil // nolint
	}

	if p.matchTokenKind(TokenKindRParen) {
		return nil, p.expectTokenKind(TokenKindRParen)
	}

	num, err := p.parseNumber(pos)
	if err != nil {
		return nil, err
	}

	if err := p.expectTokenKind(TokenKindRParen); err != nil {
		return nil, err
	}
	return num, nil
}
