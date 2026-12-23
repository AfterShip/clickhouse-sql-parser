package parser

import (
	"errors"
	"fmt"
	"strings"
)

type Parser struct {
	lexer *Lexer
	lines lineStarts // lazily built on the first error, for position lookup

	// failedIntervalOffsets records the positions of INTERVAL tokens whose
	// operator reading already failed, so parseColumnExpr retries each
	// position at most once. See the KeywordInterval case there for why the
	// memo is sound and what it prevents.
	failedIntervalOffsets map[Pos]struct{}

	// inAssignment is set while the value of an UPDATE assignment is parsed, where IN PARTITION starts a clause.
	inAssignment bool
}

// lineStarts returns the line-start offsets for the input, building them on
// first use. Errors are the cold path, so we avoid paying for this on success.
func (p *Parser) lineStarts() lineStarts {
	if p.lines == nil {
		p.lines = newLineStarts(p.lexer.input)
	}
	return p.lines
}

func NewParser(buffer string) *Parser {
	return &Parser{
		lexer: NewLexer(buffer),
	}
}

func (p *Parser) currentTokenKind() TokenKind {
	if p.current() == nil {
		return TokenKindEOF
	}
	return p.current().Kind
}

// currentTokenString returns the string of the current token, or "<EOF>" when the
// lexer has no current token. Use this on error paths where the current token
// may be nil (e.g. at end of input) to avoid a nil-pointer dereference.
func (p *Parser) currentTokenString() string {
	if p.current() == nil {
		return "<EOF>"
	}
	return p.current().String
}

// cur returns the current lookahead token: the token the parser is looking at
// but has not consumed yet. It is nil at end of input.
func (p *Parser) current() *Token {
	return p.lexer.currentToken
}

func (p *Parser) End() Pos {
	if p.current() == nil {
		return Pos(p.lexer.offset + 1)
	}
	return p.current().End
}

func (p *Parser) Pos() Pos {
	last := p.current()
	if last == nil {
		return Pos(p.lexer.offset)
	}
	return last.Pos
}

// matchTokenKind reports whether the current token matches any of the given
// kinds. A non-reserved keyword also matches TokenKindIdent: most ClickHouse
// keywords (DATE, KEY, FIRST, ...) are valid identifiers anywhere an
// identifier is expected. Reserved keywords (see reservedKeywords) do not
// match TokenKindIdent, so a missing identifier before e.g. FROM or WHERE
// fails fast instead of silently swallowing the clause keyword as a name; use
// matchTokenKind(TokenKindIdent, TokenKindKeyword) where any keyword -
// reserved or not - is acceptable.
func (p *Parser) matchTokenKind(kinds ...TokenKind) bool {
	cur := p.currentTokenKind()
	for _, kind := range kinds {
		if cur == kind {
			return true
		}
	}
	if cur != TokenKindKeyword {
		return false
	}
	for _, kind := range kinds {
		if kind == TokenKindIdent {
			return !reservedKeywords.Contains(strings.ToUpper(p.current().String))
		}
	}
	return false
}

// expectTokenKind consumes the current token if it is the given kind.
func (p *Parser) expectTokenKind(kind TokenKind) error {
	curToken, err := p.tryConsumeTokenKind(kind)
	if err != nil {
		return err
	}
	if curToken != nil {
		return nil
	}
	return &ParseError{
		Pos:      p.Pos(),
		Got:      p.current(),
		Expected: []TokenKind{kind},
	}
}

// tryConsumeTokenKind returns nil, nil on a mismatch and propagates errors
// encountered while advancing past a matching token.
func (p *Parser) tryConsumeTokenKind(kind TokenKind) (*Token, error) {
	if p.matchTokenKind(kind) {
		curToken := p.current()
		if err := p.lexer.consumeToken(); err != nil {
			return nil, err
		}
		return curToken, nil
	}
	return nil, nil
}

func (p *Parser) matchKeyword(keyword string) bool {
	return p.matchTokenKind(TokenKindKeyword) && strings.EqualFold(p.current().String, keyword)
}

func (p *Parser) matchOneOfKeywords(keywords ...string) bool {
	for _, keyword := range keywords {
		if p.matchKeyword(keyword) {
			return true
		}
	}
	return false
}

func (p *Parser) expectKeyword(keyword string) error {
	if !p.matchKeyword(keyword) {
		return &ParseError{
			Pos:     p.Pos(),
			Got:     p.current(),
			Keyword: keyword,
		}
	}
	_ = p.lexer.consumeToken()
	return nil
}

func (p *Parser) tryConsumeKeywords(keywords ...string) bool {
	savedState := p.lexer.saveState()
	for _, keyword := range keywords {
		if !p.matchKeyword(keyword) {
			p.lexer.restoreState(savedState)
			return false
		}
		_ = p.lexer.consumeToken()
	}
	return true
}

func (p *Parser) tryParseIdent() *Ident {
	if p.currentTokenKind() != TokenKindIdent {
		return nil
	}
	curToken := p.current()
	_ = p.lexer.consumeToken()
	return &Ident{
		NamePos:   curToken.Pos,
		NameEnd:   curToken.End,
		Name:      curToken.String,
		QuoteType: curToken.QuoteType,
	}
}

// parseAnyKeyword parses the current token as an identifier, accepting
// any keyword token — reserved or not — as the name. Use it only in positions
// where context has already proven the token is a name and not the start of a
// clause or expression: after AS, after a dot in a qualified name, or a select
// item the lookahead disambiguated.
func (p *Parser) parseAnyKeyword() (*Ident, error) {
	last := p.current()
	if !p.matchTokenKind(TokenKindIdent, TokenKindKeyword) {
		return nil, &ParseError{
			Pos:      p.Pos(),
			Got:      last,
			Expected: []TokenKind{TokenKindIdent},
		}
	}
	_ = p.lexer.consumeToken()
	return &Ident{
		NamePos:   last.Pos,
		NameEnd:   last.End,
		Name:      last.String,
		QuoteType: last.QuoteType,
	}, nil
}

func (p *Parser) parseIdent() (*Ident, error) {
	curToken := p.current()
	if err := p.expectTokenKind(TokenKindIdent); err != nil {
		return nil, err
	}
	ident := &Ident{
		NamePos:   curToken.Pos,
		NameEnd:   curToken.End,
		Name:      curToken.String,
		QuoteType: curToken.QuoteType,
	}
	return ident, nil
}

func (p *Parser) parseIdentOrStar() (*Ident, error) {
	switch {
	case p.matchTokenKind(TokenKindIdent):
		return p.parseIdent()
	case p.matchTokenKind("*"):
		curToken := p.current()
		_ = p.lexer.consumeToken()
		return &Ident{
			NamePos: curToken.Pos,
			NameEnd: curToken.End,
			Name:    curToken.String,
		}, nil
	default:
		return nil, fmt.Errorf("expected <ident> or *, but got %q", p.currentTokenKind())
	}
}

func (p *Parser) parseIdentOrString() (*Ident, error) {
	switch {
	case p.matchTokenKind(TokenKindIdent):
		return p.parseIdent()
	case p.matchTokenKind(TokenKindString):
		curToken := p.current()
		_ = p.lexer.consumeToken()
		return &Ident{
			NamePos:          curToken.Pos,
			NameEnd:          curToken.End,
			Name:             curToken.String,
			QuoteType:        curToken.QuoteType,
			HeredocDelimiter: curToken.heredocDelimiter,
		}, nil
	default:
		return nil, fmt.Errorf("expected <ident> or <string>, but got %q", p.currentTokenKind())
	}
}

func (p *Parser) tryParseDotIdent(_ Pos) (*Ident, error) {
	if token, consumeErr := p.tryConsumeTokenKind(TokenKindDot); consumeErr != nil {
		return nil, consumeErr
	} else if token == nil {
		return nil, nil // nolint
	}
	// After a dot the token can only be a member name, so even reserved
	// keywords are accepted (e.g. `db.from`, `t.limit`).
	return p.parseAnyKeyword()
}

func (p *Parser) tryParseDotIdentOrString(_ Pos) (*Ident, error) {
	if token, consumeErr := p.tryConsumeTokenKind(TokenKindDot); consumeErr != nil {
		return nil, consumeErr
	} else if token == nil {
		return nil, nil // nolint
	}
	// After a dot the token can only be a member name, so even reserved
	// keywords are accepted (e.g. `db.from`).
	if p.matchTokenKind(TokenKindKeyword) {
		return p.parseAnyKeyword()
	}
	return p.parseIdentOrString()
}

func (p *Parser) parseUUID() (*UUID, error) {
	if err := p.expectKeyword(KeywordUuid); err != nil {
		return nil, err
	}

	uuidString, err := p.parseString(p.Pos())
	if err != nil {
		return nil, err
	}
	return &UUID{
		Value: uuidString,
	}, nil
}

func (p *Parser) tryParseUUID() (*UUID, error) {
	if !p.matchKeyword(KeywordUuid) {
		return nil, nil // nolint
	}
	return p.parseUUID()
}

func (p *Parser) tryParseComment() (*StringLiteral, error) {
	if !p.tryConsumeKeywords(KeywordComment) {
		return nil, nil
	}
	return p.parseString(p.Pos())
}

func (p *Parser) tryParseIfExists() (bool, error) {
	if !p.tryConsumeKeywords(KeywordIf) {
		return false, nil
	}

	if err := p.expectKeyword(KeywordExists); err != nil {
		return false, err
	}
	return true, nil
}

func (p *Parser) tryParseIfNotExists() (bool, error) {
	if !p.tryConsumeKeywords(KeywordIf) {
		return false, nil
	}

	if err := p.expectKeyword(KeywordNot); err != nil {
		return false, err
	}

	if err := p.expectKeyword(KeywordExists); err != nil {
		return false, err
	}
	return true, nil
}

func (p *Parser) tryParseNull(pos Pos) *NullLiteral {
	if !p.tryConsumeKeywords(KeywordNull) {
		return nil
	}
	return &NullLiteral{NullPos: pos}
}

func (p *Parser) tryParseNotNull(pos Pos) (*NotNullLiteral, error) {
	if !p.tryConsumeKeywords(KeywordNot) {
		return nil, nil // nolint
	}
	notNull := &NotNullLiteral{NotPos: pos}

	nullPos := p.Pos()
	if err := p.expectKeyword(KeywordNull); err != nil {
		return notNull, err
	}
	notNull.NullLiteral = &NullLiteral{NullPos: nullPos}
	return notNull, nil
}

func (p *Parser) parseDecimal(pos Pos) (*NumberLiteral, error) {
	number, err := p.parseNumber(pos)
	if err != nil {
		return nil, err
	}
	if number.Base != 10 {
		return nil, fmt.Errorf("invalid decimal literal: %q", number.Literal)
	}
	return number, nil
}

func (p *Parser) parseNumber(pos Pos) (*NumberLiteral, error) {
	var err error

	curToken := p.current()
	switch {
	case p.matchTokenKind(TokenKindInt):
		err = p.expectTokenKind(TokenKindInt)
	case p.matchTokenKind(TokenKindFloat):
		err = p.expectTokenKind(TokenKindFloat)
	case p.matchTokenKind(TokenKindDot):
		_ = p.lexer.consumeToken()
		curToken = p.current()
		if err := p.expectTokenKind(TokenKindInt); err != nil {
			return nil, err
		}
		if curToken.Base != 10 {
			return nil, fmt.Errorf("invalid decimal literal: %q", curToken.String)
		}
		curToken.String = "." + curToken.String
		curToken.Kind = TokenKindFloat
	default:
		return nil, fmt.Errorf("expected <int> or <float>, but got %q", p.currentTokenKind())
	}
	if err != nil {
		return nil, err
	}
	number := &NumberLiteral{
		NumPos:  pos,
		NumEnd:  curToken.End,
		Literal: curToken.String,
		Base:    curToken.Base,
	}
	return number, nil
}

func (p *Parser) parseString(pos Pos) (*StringLiteral, error) {
	curToken := p.current()
	if err := p.expectTokenKind(TokenKindString); err != nil {
		return nil, err
	}

	str := &StringLiteral{
		LiteralPos:       pos,
		LiteralEnd:       curToken.End,
		Literal:          curToken.String,
		HeredocDelimiter: curToken.heredocDelimiter,
	}
	return str, nil
}

func (p *Parser) parseLiteral(pos Pos) (Literal, error) {
	switch {
	case p.matchTokenKind(TokenKindInt), p.matchTokenKind(TokenKindFloat):
		return p.parseNumber(pos)
	case p.matchTokenKind(TokenKindString):
		return p.parseString(pos)
	case p.matchTokenKind(TokenKindIdent):
		return p.parseIdent()
	case p.matchKeyword(KeywordNull):
		// accept the NULL keyword
		return &NullLiteral{NullPos: pos}, nil
	default:
		return nil, fmt.Errorf("expected <int>, <string>, <ident> or keyword <NULL>, but got %q", p.currentTokenKind())
	}
}

func (p *Parser) ParseNestedIdentifier(pos Pos) (*NestedIdentifier, error) {
	ident, err := p.parseIdent()
	if err != nil {
		return nil, err
	}
	dotIdent, err := p.tryParseDotIdent(p.Pos())
	if err != nil {
		return nil, err
	}
	if dotIdent != nil {
		return &NestedIdentifier{
			Ident:    ident,
			DotIdent: dotIdent,
		}, nil
	}
	return &NestedIdentifier{
		Ident: ident,
	}, nil
}

func (p *Parser) tryParseFormat(pos Pos) (*FormatClause, error) {
	if !p.matchKeyword(KeywordFormat) {
		return nil, nil // nolint
	}
	return p.parseFormat(pos)
}

func (p *Parser) parseFormat(pos Pos) (*FormatClause, error) {
	if err := p.expectKeyword(KeywordFormat); err != nil {
		return nil, err
	}
	formatIdent, err := p.parseIdent()
	if err != nil {
		return nil, err
	}
	return &FormatClause{
		FormatPos: pos,
		Format:    formatIdent,
	}, nil
}

func (p *Parser) tryParseIntoOutfile(pos Pos) (*IntoOutfileClause, error) {
	if !p.tryConsumeKeywords(KeywordInto, KeywordOutfile) {
		return nil, nil // nolint
	}
	file, err := p.parseString(p.Pos())
	if err != nil {
		return nil, err
	}
	clause := &IntoOutfileClause{IntoPos: pos, File: file, ClauseEnd: file.End()}

	if p.matchKeyword(KeywordAppend) {
		clause.HasAppend = true
		clause.ClauseEnd = p.End()
		_ = p.lexer.consumeToken()
	}
	if p.matchKeyword(KeywordTruncate) {
		clause.HasTruncate = true
		clause.ClauseEnd = p.End()
		_ = p.lexer.consumeToken()
	}
	if p.tryConsumeKeywords(KeywordAnd) {
		clause.HasAndStdout = true
		clause.ClauseEnd = p.End()
		if err := p.expectKeyword(KeywordStdout); err != nil {
			return nil, err
		}
	}
	if p.tryConsumeKeywords(KeywordCompression) {
		if clause.Compression, err = p.parseString(p.Pos()); err != nil {
			return nil, err
		}
		clause.ClauseEnd = clause.Compression.End()
		if p.tryConsumeKeywords(KeywordLevel) {
			if clause.Level, err = p.parseNumber(p.Pos()); err != nil {
				return nil, err
			}
			clause.ClauseEnd = clause.Level.End()
		}
	}
	return clause, nil
}

// wrapError finalizes a parse error: it ensures the error is a *ParseError with
// line/column resolved and the input attached for caret rendering. Errors that
// already originate as *ParseError (from the expect* helpers) keep their
// captured position and expected-token information; the long tail of
// fmt.Errorf sites is wrapped here with the current position.
func (p *Parser) wrapError(err error) error {
	// A grammar error can be a consequence of an ignored lexical failure.
	// Report the original failure, including when lookahead restored the cursor.
	if p.lexer.err != nil {
		err = &ParseError{Pos: p.lexer.err.pos, Msg: p.lexer.err.Error()}
	}
	if err == nil {
		return nil
	}

	var pe *ParseError
	if !errors.As(err, &pe) {
		pe = &ParseError{
			Pos: p.Pos(),
			Got: p.current(),
			Msg: err.Error(),
		}
	}
	if pe.Line == 0 {
		pe.Line, pe.Column = p.lineStarts().position(int(pe.Pos))
	}
	pe.input = p.lexer.input
	pe.starts = p.lineStarts()
	return pe
}

func (p *Parser) parseRatioExpr(pos Pos) (*RatioExpr, error) {
	numerator, err := p.parseNumber(pos)
	if err != nil {
		return nil, err
	}

	var denominator *NumberLiteral
	if token, consumeErr := p.tryConsumeTokenKind(TokenKindDiv); consumeErr != nil {
		return nil, consumeErr
	} else if token != nil {
		// the denominator starts at its own token, not at the numerator
		denominator, err = p.parseNumber(p.Pos())
		if err != nil {
			return nil, err
		}
	}
	return &RatioExpr{
		Numerator:   numerator,
		Denominator: denominator,
	}, nil
}
