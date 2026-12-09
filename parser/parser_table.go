package parser

import (
	"errors"
	"fmt"
	"strings"
)

func (p *Parser) parseDDL(pos Pos) (DDL, error) {
	switch {
	case p.matchKeyword(KeywordCreate),
		p.matchKeyword(KeywordAttach):
		isAttach := p.matchKeyword(KeywordAttach)
		_ = p.lexer.consumeToken()
		orReplace := p.tryConsumeKeywords(KeywordOr, KeywordReplace)
		if orReplace {
			// MATERIALIZED VIEW accepts OR REPLACE only under CREATE;
			// ClickHouse rejects an ATTACH OR REPLACE combination.
			if isAttach {
				if !p.matchOneOfKeywords(KeywordTemporary, KeywordTable, KeywordView, KeywordFunction, KeywordDictionary) {
					return nil, fmt.Errorf("expected keyword: TEMPORARY|TABLE|VIEW|FUNCTION|DICTIONARY, but got %q", p.currentTokenString())
				}
			} else if !p.matchOneOfKeywords(KeywordTemporary, KeywordTable, KeywordView, KeywordFunction, KeywordDictionary, KeywordMaterialized) {
				return nil, fmt.Errorf("expected keyword: TEMPORARY|TABLE|VIEW|FUNCTION|DICTIONARY|MATERIALIZED, but got %q", p.currentTokenString())
			}
		}
		switch {
		case p.matchKeyword(KeywordRow), p.matchKeyword(KeywordPolicy):
			if isAttach {
				return nil, fmt.Errorf("ATTACH ROW POLICY is an internal access-storage format")
			}
			return p.parseCreateRowPolicy(pos)
		case p.matchKeyword(KeywordNamed):
			return p.parseCreateNamedCollection(pos)
		case p.matchKeyword(KeywordDatabase):
			return p.parseCreateDatabase(pos)
		case p.matchKeyword(KeywordDictionary):
			return p.parseCreateDictionary(pos, orReplace)
		case p.matchKeyword(KeywordTable),
			p.matchKeyword(KeywordTemporary):
			return p.parseCreateTable(pos, orReplace)
		case p.matchKeyword(KeywordFunction):
			return p.parseCreateFunction(pos, orReplace)
		case p.matchKeyword(KeywordMaterialized):
			return p.parseCreateMaterializedView(pos, orReplace)
		case p.matchKeyword(KeywordLive):
			return p.parseCreateLiveView(pos)
		case p.matchKeyword(KeywordView):
			return p.parseCreateView(pos, orReplace)
		case p.matchKeyword(KeywordRole):
			return p.parseCreateRole(pos)
		case p.matchKeyword(KeywordUser):
			return p.parseCreateUser(pos)
		default:
			return nil, fmt.Errorf("expected keyword: NAMED|DATABASE|DICTIONARY|TABLE|VIEW|ROLE|USER|FUNCTION|MATERIALIZED, but got %q",
				p.currentTokenKind())
		}
	case p.matchKeyword(KeywordAlter):
		_ = p.lexer.consumeToken()
		switch {
		case p.matchKeyword(KeywordRow), p.matchKeyword(KeywordPolicy):
			return p.parseAlterRowPolicy(pos)
		case p.matchKeyword(KeywordRole):
			return p.parseAlterRole(pos)
		case p.matchKeyword(KeywordTable):
			return p.parseAlterTable(pos)
		default:
			return nil, fmt.Errorf("expected keyword: TABLE|ROLE, but got %q", p.currentTokenString())
		}
	case p.matchKeyword(KeywordDrop),
		p.matchKeyword(KeywordDetach):
		isDrop := p.matchKeyword(KeywordDrop)
		_ = p.lexer.consumeToken()
		switch {
		case p.matchKeyword(KeywordRow), p.matchKeyword(KeywordPolicy):
			if !isDrop {
				return nil, fmt.Errorf("DETACH ROW POLICY is not supported")
			}
			return p.parseDropRowPolicy(pos)
		case p.matchKeyword(KeywordDatabase):
			return p.parseDropDatabase(pos, !isDrop)
		case p.matchKeyword(KeywordTemporary),
			p.matchKeyword(KeywordView),
			p.matchKeyword(KeywordDictionary),
			p.matchKeyword(KeywordTable):
			return p.parseDropStmt(pos, !isDrop)
		case p.matchKeyword(KeywordUser),
			p.matchKeyword(KeywordRole):
			if !isDrop {
				return nil, fmt.Errorf("DETACH USER and DETACH ROLE are not supported")
			}
			return p.parserDropUserOrRole(pos)
		default:
			return nil, fmt.Errorf("expected keyword: DATABASE|TABLE, but got %q", p.currentTokenString())
		}
	case p.matchKeyword(KeywordTruncate):
		if p.peekKeyword(KeywordDatabase) || p.peekKeyword(KeywordAll) || p.peekKeyword(KeywordTables) {
			return p.parseTruncateDatabase(pos)
		}
		return p.parseTruncateTable(pos)
	case p.matchKeyword(KeywordRename):
		return p.parseRenameStmt(pos)
	}
	return nil, nil // nolint
}

func (p *Parser) parseCreateDatabase(pos Pos) (*CreateDatabase, error) {
	if err := p.expectKeyword(KeywordDatabase); err != nil {
		return nil, err
	}

	// try to parse IF NOT EXISTS clause
	ifNotExists, err := p.tryParseIfNotExists()
	if err != nil {
		return nil, err
	}
	// parse database name
	name, err := p.parseIdent()
	if err != nil {
		return nil, err
	}
	StatementEnd := name.End()
	onCluster, err := p.tryParseClusterClause(p.Pos())
	if err != nil {
		return nil, err
	}
	if onCluster != nil {
		StatementEnd = onCluster.End()
	}
	engineExpr, err := p.tryParseEngineExpr(p.Pos())
	if err != nil {
		return nil, err
	}
	if engineExpr != nil {
		StatementEnd = engineExpr.End()
	}
	commentExpr, err := p.tryParseComment()
	if err != nil {
		return nil, err
	}
	return &CreateDatabase{
		CreatePos:    pos,
		StatementEnd: StatementEnd,
		Name:         name,
		IfNotExists:  ifNotExists,
		OnCluster:    onCluster,
		Engine:       engineExpr,
		Comment:      commentExpr,
	}, nil
}

func (p *Parser) parseCreateDictionary(pos Pos, orReplace bool) (*CreateDictionary, error) {
	if err := p.expectKeyword(KeywordDictionary); err != nil {
		return nil, err
	}

	createDict := &CreateDictionary{
		CreatePos: pos,
		OrReplace: orReplace,
	}

	// parse IF NOT EXISTS clause if exists
	var err error
	createDict.IfNotExists, err = p.tryParseIfNotExists()
	if err != nil {
		return nil, err
	}

	// parse dictionary name
	name, err := p.parseTableIdentifier(p.Pos())
	if err != nil {
		return nil, err
	}
	createDict.Name = name

	// try parse UUID clause if exists
	uuid, err := p.tryParseUUID()
	if err != nil {
		return nil, err
	}
	createDict.UUID = uuid

	// parse ON CLUSTER clause if exists
	onCluster, err := p.tryParseClusterClause(p.Pos())
	if err != nil {
		return nil, err
	}
	createDict.OnCluster = onCluster

	// parse dictionary schema clause (required)
	schema, err := p.parseDictionarySchemaClause(p.Pos())
	if err != nil {
		return nil, err
	}
	createDict.Schema = schema

	// parse dictionary engine clause (required)
	engine, err := p.parseDictionaryEngineClause(p.Pos())
	if err != nil {
		return nil, err
	}
	createDict.Engine = engine
	createDict.StatementEnd = engine.End()

	// parse COMMENT clause if exists
	comment, err := p.tryParseComment()
	if err != nil {
		return nil, err
	}
	createDict.Comment = comment
	if comment != nil {
		createDict.StatementEnd = comment.End()
	}

	return createDict, nil
}

func (p *Parser) parseCreateNamedCollection(pos Pos) (*CreateNamedCollection, error) {
	if err := p.expectKeyword(KeywordNamed); err != nil {
		return nil, err
	}

	if err := p.expectKeyword(KeywordCollection); err != nil {
		return nil, err
	}

	createCollection := &CreateNamedCollection{
		CreatePos: pos,
	}

	// parse IF NOT EXISTS clause if exists
	var err error
	createCollection.IfNotExists, err = p.tryParseIfNotExists()
	if err != nil {
		return nil, err
	}

	// parse collection name
	name, err := p.parseIdent()
	if err != nil {
		return nil, err
	}
	createCollection.Name = name

	// parse ON CLUSTER clause if exists
	onCluster, err := p.tryParseClusterClause(p.Pos())
	if err != nil {
		return nil, err
	}
	createCollection.OnCluster = onCluster

	// parse AS keyword
	if err := p.expectKeyword(KeywordAs); err != nil {
		return nil, err
	}

	// parse parameters
	params := make([]*NamedCollectionParam, 0)
	for !p.lexer.isEOF() {
		param, err := p.parseNamedCollectionParam(p.Pos())
		if err != nil {
			return nil, err
		}
		params = append(params, param)

		// Check if there's another parameter
		if token, consumeErr := p.tryConsumeTokenKind(TokenKindComma); consumeErr != nil {
			return nil, consumeErr
		} else if token == nil {
			break
		}
	}
	createCollection.Params = params

	if len(params) > 0 {
		createCollection.StatementEnd = params[len(params)-1].End()
	} else if onCluster != nil {
		createCollection.StatementEnd = onCluster.End()
	} else {
		createCollection.StatementEnd = name.End()
	}

	return createCollection, nil
}

func (p *Parser) parseNamedCollectionParam(pos Pos) (*NamedCollectionParam, error) {
	name, err := p.parseIdent()
	if err != nil {
		return nil, err
	}

	if err := p.expectTokenKind(TokenKindSingleEQ); err != nil {
		return nil, err
	}

	// Parse the value - can be string, number, or identifier
	var value Expr
	switch {
	case p.matchTokenKind(TokenKindString):
		literal, err := p.parseLiteral(p.Pos())
		if err != nil {
			return nil, err
		}
		value = literal
	case p.matchTokenKind(TokenKindInt), p.matchTokenKind(TokenKindFloat):
		literal, err := p.parseLiteral(p.Pos())
		if err != nil {
			return nil, err
		}
		value = literal
	case p.matchTokenKind(TokenKindIdent):
		ident, err := p.parseIdent()
		if err != nil {
			return nil, err
		}
		value = ident
	default:
		return nil, fmt.Errorf("expected string, number or identifier in named collection parameter, got %s", p.currentTokenKind())
	}

	param := &NamedCollectionParam{
		ParamPos: pos,
		Name:     name,
		Value:    value,
	}

	// Parse optional [NOT] OVERRIDABLE clause
	if p.tryConsumeKeywords(KeywordNot) {
		param.NotOverridable = true
		if err := p.expectKeyword(KeywordOverridable); err != nil {
			return nil, err
		}
	} else if p.tryConsumeKeywords(KeywordOverridable) {
		param.Overridable = true
	}

	return param, nil
}

func (p *Parser) parseCreateTable(pos Pos, orReplace bool) (*CreateTable, error) {
	createTable := &CreateTable{CreatePos: pos, OrReplace: orReplace}
	createTable.HasTemporary = p.tryConsumeKeywords(KeywordTemporary)

	if err := p.expectKeyword(KeywordTable); err != nil {
		return nil, err
	}

	// parse IF NOT EXISTS clause if exists
	var err error
	createTable.IfNotExists, err = p.tryParseIfNotExists()
	if err != nil {
		return nil, err
	}

	tableIdentifier, err := p.parseTableIdentifier(p.Pos())
	if err != nil {
		return nil, err
	}
	createTable.Name = tableIdentifier

	// try parse UUID clause if exists
	uuid, err := p.tryParseUUID()
	if err != nil {
		return nil, err
	}
	createTable.UUID = uuid
	// parse ON CLUSTER clause if exists
	onCluster, err := p.tryParseClusterClause(p.Pos())
	if err != nil {
		return nil, err
	}
	createTable.OnCluster = onCluster

	tableSchema, err := p.parseTableSchemaClause(p.Pos())
	if err != nil {
		return nil, err
	}
	createTable.TableSchema = tableSchema

	engineExpr, err := p.tryParseEngineExpr(p.Pos())
	if err != nil {
		return nil, err
	}
	if engineExpr != nil {
		createTable.Engine = engineExpr
		createTable.StatementEnd = engineExpr.End()
	}

	if p.tryConsumeKeywords(KeywordAs) {
		// After AS, we can have: SELECT/WITH (with or without parens), or table_function(...)
		// Check if it's a SELECT/WITH query (explicitly check keywords/paren before ident)
		if p.matchKeyword(KeywordSelect) || p.matchKeyword(KeywordWith) || p.matchTokenKind(TokenKindLParen) {
			// It's a SELECT or WITH query (with or without parentheses)
			subQuery, err := p.parseSubQuery(p.Pos())
			if err != nil {
				return nil, err
			}
			createTable.SubQuery = subQuery
			createTable.StatementEnd = subQuery.End()
		} else if p.matchTokenKind(TokenKindIdent) {
			// It's a table function: remote(...), remoteSecure(...), etc.
			ident, err := p.parseIdent()
			if err != nil {
				return nil, err
			}
			if p.matchTokenKind(TokenKindLParen) {
				argsExpr, err := p.parseTableArgList(p.Pos())
				if err != nil {
					return nil, err
				}
				tableFunc := &TableFunctionExpr{
					Name: ident,
					Args: argsExpr,
				}
				createTable.TableFunction = tableFunc
				createTable.StatementEnd = tableFunc.End()
			} else {
				return nil, fmt.Errorf("expected ( after identifier in AS clause, got %q", p.currentTokenKind())
			}
		} else {
			return nil, fmt.Errorf("expected SELECT, WITH or identifier after AS, got %q", p.currentTokenKind())
		}
	}

	comment, err := p.tryParseComment()
	if err != nil {
		return nil, err
	}
	createTable.Comment = comment
	return createTable, nil
}

func (p *Parser) parseIdentOrFunction(_ Pos) (Expr, error) {
	var ident *Ident
	var err error
	if p.matchTokenKind(TokenKindKeyword) &&
		(p.peekTokenKind(TokenKindLParen) || p.peekTokenKind(TokenKindDot)) {
		// Reserved keywords remain valid when context proves they are function
		// names or the first field of a qualified name.
		ident, err = p.parseAnyKeyword()
	} else {
		ident, err = p.parseIdent()
	}
	if err != nil {
		return nil, err
	}
	switch {
	case p.matchTokenKind(TokenKindLBracket):
		params, err := p.parseArrayParams(p.Pos())
		if err != nil {
			return nil, err
		}
		return &ObjectParams{
			Object: ident,
			Params: params,
		}, nil
	case p.matchTokenKind(TokenKindLParen):
		var params *ParamExprList
		if form, ok := keywordArgFunctions[strings.ToUpper(ident.Name)]; ok {
			params, err = p.parseKeywordArgFunctionParams(p.Pos(), form)
		} else {
			params, err = p.parseFunctionParams(p.Pos())
		}
		if err != nil {
			return nil, err
		}
		funcExpr := &FunctionExpr{
			Name:   ident,
			Params: params,
		}

		overPos := p.Pos()
		if p.tryConsumeKeywords(KeywordOver) {
			var overExpr Expr
			switch {
			case p.matchTokenKind(TokenKindIdent, TokenKindKeyword):
				// After OVER a bare token can only be a window name, so even
				// reserved keywords are accepted (e.g. `OVER order`),
				// mirroring the WINDOW clause definition side.
				overExpr, err = p.parseAnyKeyword()
			case p.matchTokenKind(TokenKindLParen):
				overExpr, err = p.parseWindowCondition(p.Pos())
				if err != nil {
					return nil, err
				}
			default:
				return nil, fmt.Errorf("expected window name or (, but got %q", p.currentTokenKind())
			}

			if err != nil {
				return nil, err
			}
			return &WindowFunctionExpr{
				Function: funcExpr,
				OverPos:  overPos,
				OverExpr: overExpr,
			}, nil
		}
		return funcExpr, nil
	case p.matchTokenKind(TokenKindDot) && !p.peekTokenKind(TokenKindColon):
		_ = p.lexer.consumeToken()
		switch {
		case p.matchTokenKind(TokenKindIdent, TokenKindKeyword):
			fields := []*Ident{ident}
			for {
				// After a dot the token can only be a member name, so even
				// reserved keywords are accepted (e.g. `t.from`).
				child, err := p.parseAnyKeyword()
				if err != nil {
					return nil, err
				}
				fields = append(fields, child)
				// A number after the dot is a tuple element index, as in
				// t.col.1, which the caller reads as an index operation.
				if !p.matchTokenKind(TokenKindDot) || p.peekTokenKind(TokenKindColon) || p.peekTokenKind(TokenKindInt) {
					break
				}
				_ = p.lexer.consumeToken()
			}
			return &Path{Fields: fields}, nil
		case p.matchTokenKind("*"):
			nextIdent, err := p.parseColumnStar(p.Pos())
			if err != nil {
				return nil, err
			}
			return &NestedIdentifier{
				Ident:    ident,
				DotIdent: nextIdent,
			}, nil
		case p.matchTokenKind(TokenKindInt):
			i, err := p.parseNumber(p.Pos())
			if err != nil {
				return nil, err
			}
			return &IndexOperation{
				Object:    ident,
				Operation: TokenKindDot,
				Index:     i,
			}, nil
		default:
			return nil, fmt.Errorf("expected IDENT, NUMBER or *, but got %q", p.currentTokenKind())
		}
	}
	return ident, nil
}

func (p *Parser) parseTableIdentifier(_ Pos) (*TableIdentifier, error) {
	ident, err := p.parseIdentOrString()
	if err != nil {
		return nil, err
	}
	dotIdent, err := p.tryParseDotIdentOrString(p.Pos())
	if err != nil {
		return nil, err
	}
	if dotIdent != nil {
		return &TableIdentifier{
			Database: ident,
			Table:    dotIdent,
		}, nil
	}
	return &TableIdentifier{
		Table: ident,
	}, nil
}

func (p *Parser) parseTableSchemaClause(pos Pos) (*TableSchemaClause, error) {
	switch {
	case p.matchTokenKind(TokenKindLParen):
		// parse column definitions
		if err := p.expectTokenKind(TokenKindLParen); err != nil {
			return nil, err
		}

		columns, err := p.parseTableColumns()
		if err != nil {
			return nil, err
		}

		rightParenPos := p.Pos()
		if err := p.expectTokenKind(TokenKindRParen); err != nil {
			return nil, err
		}
		return &TableSchemaClause{
			SchemaPos: pos,
			SchemaEnd: rightParenPos,
			Columns:   columns,
		}, nil
	case p.matchKeyword(KeywordAs) && !p.peekKeyword(KeywordSelect) && !p.peekKeyword(KeywordWith) && !p.peekTokenKind(TokenKindLParen):
		// Handle AS only if followed by identifier (not SELECT/WITH/LPAREN)
		// This handles: AS ident, AS ident.ident, AS ident(...)
		// CREATE TABLE will handle: AS SELECT, AS WITH, AS (SELECT ...)
		p.tryConsumeKeywords(KeywordAs)

		ident, err := p.parseIdent()
		if err != nil {
			return nil, err
		}
		switch {
		case p.matchTokenKind(TokenKindDot):
			// it's a database.table
			dotIdent, err := p.tryParseDotIdent(p.Pos())
			if err != nil {
				return nil, err
			}
			return &TableSchemaClause{
				SchemaPos: pos,
				SchemaEnd: dotIdent.End(),
				AliasTable: &TableIdentifier{
					Database: ident,
					Table:    dotIdent,
				},
			}, nil
		case p.matchTokenKind(TokenKindLParen):
			// it's a table function
			argsExpr, err := p.parseTableArgList(pos)
			if err != nil {
				return nil, err
			}
			return &TableSchemaClause{
				SchemaPos: pos,
				SchemaEnd: p.End(),
				TableFunction: &TableFunctionExpr{
					Name: ident,
					Args: argsExpr,
				},
			}, nil
		default:
			return &TableSchemaClause{
				SchemaPos: pos,
				SchemaEnd: p.End(),
				AliasTable: &TableIdentifier{
					Table: ident,
				},
			}, nil
		}
	}
	// no schema is ok for MATERIALIZED VIEW
	return nil, nil
}

func (p *Parser) parseTableColumns() ([]Expr, error) {
	columns := make([]Expr, 0)
	for !p.lexer.isEOF() {
		switch {
		case p.matchKeyword(KeywordIndex):
			indexPos := p.Pos()
			_ = p.lexer.consumeToken()
			index, err := p.parseTableIndex(indexPos)
			if err != nil {
				return nil, err
			}
			columns = append(columns, index)
		case p.matchKeyword(KeywordConstraint):
			constraintPos := p.Pos()
			_ = p.lexer.consumeToken()
			ident, err := p.parseIdent()
			if err != nil {
				return nil, err
			}
			if err := p.expectKeyword(KeywordCheck); err != nil {
				return nil, err
			}
			expr, err := p.parseExpr(p.Pos())
			if err != nil {
				return nil, err
			}
			columns = append(columns, &ConstraintClause{
				ConstraintPos: constraintPos,
				Constraint:    ident,
				Expr:          expr,
			})
		case p.matchKeyword(KeywordProjection):
			projection, err := p.parseTableProjection(p.Pos(), true)
			if err != nil {
				return nil, err
			}
			columns = append(columns, projection)
		default:
			column, err := p.tryParseTableColumnExpr(p.Pos())
			if err != nil {
				return nil, err
			}
			if column == nil {
				break
			}
			columns = append(columns, column)
		}
		if token, consumeErr := p.tryConsumeTokenKind(TokenKindComma); consumeErr != nil {
			return nil, consumeErr
		} else if token == nil {
			break
		}
	}
	// end of column definitions
	return columns, nil
}

func (p *Parser) tryParseTableColumnExpr(pos Pos) (*ColumnDef, error) {
	if !p.matchTokenKind(TokenKindIdent) {
		return nil, nil // nolint
	}
	return p.parseTableColumnExpr(pos)
}

func (p *Parser) parseTableColumnExpr(pos Pos) (*ColumnDef, error) {
	// Not a column definition, just return
	column := &ColumnDef{NamePos: pos}
	// parse column name
	name, err := p.ParseNestedIdentifier(p.Pos())
	if err != nil {
		return nil, err
	}
	column.Name = name
	columnEnd := name.End()

	if p.matchTokenKind(TokenKindIdent) && !p.matchOneOfKeywords(KeywordRemove, KeywordDefault, KeywordMaterialized, KeywordAlias, KeywordComment, KeywordCodec, KeywordTtl) {
		columnType, err := p.parseColumnType(p.Pos())
		if err != nil {
			return nil, err
		}
		column.Type = columnType
		columnEnd = columnType.End()
	}

	nullable := p.tryParseNull(p.Pos())
	if nullable != nil {
		columnEnd = nullable.End()
	}
	notNull, err := p.tryParseNotNull(p.Pos())
	if err != nil {
		return nil, err
	}
	if notNull != nil {
		columnEnd = notNull.End()
	}

	var valueExpr Expr
	switch {
	case p.tryConsumeKeywords(KeywordDefault):
		column.DefaultExpr, err = p.parseExpr(p.Pos())
		valueExpr = column.DefaultExpr
	case p.tryConsumeKeywords(KeywordMaterialized):
		column.MaterializedExpr, err = p.parseExpr(p.Pos())
		valueExpr = column.MaterializedExpr
	case p.tryConsumeKeywords(KeywordAlias):
		column.AliasExpr, err = p.parseExpr(p.Pos())
		valueExpr = column.AliasExpr
	}
	if err != nil {
		return nil, err
	}
	if valueExpr != nil {
		columnEnd = valueExpr.End()
	}

	column.ColumnEnd = columnEnd
	column.Nullable = nullable
	column.NotNull = notNull
	if err := p.parseColumnModifiers(column); err != nil {
		return nil, err
	}
	return column, nil
}

func (p *Parser) parseColumnModifiers(column *ColumnDef) error {
	for {
		var modifier Expr
		var err error
		switch {
		case p.matchKeyword(KeywordComment):
			if column.Comment != nil {
				return fmt.Errorf("duplicate COMMENT clause")
			}
			column.Comment, err = p.tryParseColumnComment(p.Pos())
			modifier = column.Comment
		case p.matchKeyword(KeywordCodec):
			if column.Codec != nil {
				return fmt.Errorf("duplicate CODEC clause")
			}
			column.Codec, err = p.tryParseCompressionCodecs(p.Pos())
			modifier = column.Codec
		case p.matchKeyword(KeywordTtl):
			if column.TTL != nil {
				return fmt.Errorf("duplicate TTL clause")
			}
			column.TTL, err = p.tryParseTTLClause(p.Pos(), false)
			modifier = column.TTL
		default:
			return nil
		}
		if err != nil {
			return err
		}
		column.ColumnEnd = modifier.End()
	}
}

func (p *Parser) parseTableArgExpr(pos Pos) (Expr, error) {
	expr, err := p.parseTableArgPrimaryExpr(pos)
	if err != nil {
		return nil, err
	}

	return p.parseInfixLoop(expr, PrecedenceUnknown)
}

func (p *Parser) parseTableArgPrimaryExpr(pos Pos) (Expr, error) {
	switch {
	case p.matchKeyword(KeywordCast):
		// CAST has its own syntax, so reading it as an ordinary function call
		// stops at the AS separator: numbers(CAST(1 + 1 AS UInt64)) failed
		// looking for ')'. CAST is not reserved, so it also matches
		// TokenKindIdent and this case has to come first.
		return p.parseColumnCastExpr(pos)
	case p.matchTokenKind(TokenKindIdent):
		ident, err := p.parseIdent()
		if err != nil {
			return nil, err
		}
		switch {
		// nest identifier
		case p.matchTokenKind(TokenKindDot):
			dotIdent, err := p.tryParseDotIdent(p.Pos())
			if err != nil {
				return nil, err
			}
			return &NestedIdentifier{
				Ident:    ident,
				DotIdent: dotIdent,
			}, nil
		case p.matchTokenKind(TokenKindLParen):
			argsExpr, err := p.parseTableArgList(pos)
			if err != nil {
				return nil, err
			}
			return &TableFunctionExpr{
				Name: ident,
				Args: argsExpr,
			}, nil
		default:
			return ident, nil
		}
	case p.matchTokenKind(TokenKindLParen):
		// a leading '(' opens a subquery only when SELECT or WITH follows,
		// e.g. remote('127.0.0.1', (SELECT 1)); anything else is a
		// parenthesized expression, e.g. numbers((1 + 1))
		if p.peekKeyword(KeywordSelect) || p.peekKeyword(KeywordWith) {
			return p.parseSubQuery(p.Pos())
		}

		return p.parseFunctionParams(p.Pos())
	case p.matchTokenKind(TokenKindInt), p.matchTokenKind(TokenKindFloat),
		p.matchTokenKind(TokenKindString), p.matchKeyword(KeywordNull):
		return p.parseLiteral(p.Pos())
	case p.matchTokenKind(TokenKindLBracket):
		return p.parseArrayParams(p.Pos())
	case p.matchTokenKind(TokenKindLBrace):
		// a query parameter such as {id:UInt64}
		return p.parseQueryParam(p.Pos())
	default:
		return nil, fmt.Errorf("unexpected token: %q, expected <Name>, <literal>", p.currentTokenString())
	}
}

func (p *Parser) parseTableArgList(pos Pos) (*TableArgListExpr, error) {
	if err := p.expectTokenKind(TokenKindLParen); err != nil {
		return nil, err
	}

	args := make([]Expr, 0)
	for !p.lexer.isEOF() && !p.matchTokenKind(TokenKindRParen) {
		// Check if this is a named parameter (identifier followed by =)
		var arg Expr
		var err error

		// Try to detect named parameter pattern: last token is identifier, next token is =
		isNamedParam := false
		lastKind := p.currentTokenKind()
		if lastKind == TokenKindIdent || lastKind == TokenKindKeyword {
			// Last token is an identifier, peek at the next token
			nextToken, peekErr := p.lexer.peekToken()

			if peekErr == nil && nextToken != nil && nextToken.Kind == TokenKindSingleEQ {
				isNamedParam = true
			}
		}

		if isNamedParam {
			// Parse as named parameter - the identifier is already the last token
			// We need to get it, consume the =, and parse the value
			name := &Ident{
				NamePos: p.current().Pos,
				NameEnd: p.current().End,
				Name:    p.current().String,
			}
			// Consume the = token
			if err := p.lexer.consumeToken(); err != nil {
				return nil, err
			}
			if err := p.expectTokenKind(TokenKindSingleEQ); err != nil {
				return nil, err
			}
			// Parse the value
			value, err := p.parseTableArgExpr(p.Pos())
			if err != nil {
				return nil, err
			}
			arg = &NamedParameterExpr{
				NamePos: name.NamePos,
				Name:    name,
				Value:   value,
			}
		} else {
			// Parse as regular table arg expression
			arg, err = p.parseTableArgExpr(p.Pos())
		}

		if err != nil {
			return nil, err
		}
		args = append(args, arg)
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

	return &TableArgListExpr{
		LeftParenPos:  pos,
		RightParenPos: rightParenPos,
		Args:          args,
	}, nil
}

func (p *Parser) tryParseClusterClause(pos Pos) (*ClusterClause, error) {
	if !p.tryConsumeKeywords(KeywordOn) {
		return nil, nil // nolint
	}
	if err := p.expectKeyword(KeywordCluster); err != nil {
		return nil, err
	}

	var expr Expr
	var err error
	switch {
	case p.matchTokenKind(TokenKindIdent):
		expr, err = p.parseIdent()
	case p.matchTokenKind(TokenKindString):
		expr, err = p.parseString(p.Pos())
	default:
		return nil, fmt.Errorf("unexpected token: %q, expected <IDENT> or <STRING>", p.currentTokenString())
	}
	if err != nil {
		return nil, err
	}
	return &ClusterClause{
		OnPos: pos,
		Expr:  expr,
	}, nil
}

func (p *Parser) tryParsePartitionByClause(pos Pos) (*PartitionByClause, error) {
	if !p.tryConsumeKeywords(KeywordPartition) {
		return nil, nil // nolint
	}

	if err := p.expectKeyword(KeywordBy); err != nil {
		return nil, err
	}

	// parse partition key list
	columnExpr, err := p.parseColumnExprListWithLParen(p.Pos())
	if err != nil {
		return nil, err
	}
	return &PartitionByClause{
		PartitionPos: pos,
		Expr:         columnExpr,
	}, nil
}

func (p *Parser) tryParsePrimaryKeyClause(pos Pos) (*PrimaryKeyClause, error) {
	if !p.tryConsumeKeywords(KeywordPrimary) {
		return nil, nil // nolint
	}

	if err := p.expectKeyword(KeywordKey); err != nil {
		return nil, err
	}

	// parse partition key list
	columnExpr, err := p.parseExpr(p.Pos())
	if err != nil {
		return nil, err
	}
	return &PrimaryKeyClause{
		PrimaryPos: pos,
		Expr:       columnExpr,
	}, nil
}

func (p *Parser) tryParseOrderByClause(pos Pos) (*OrderByClause, error) {
	if !p.tryConsumeKeywords(KeywordOrder) {
		return nil, nil // nolint
	}

	if err := p.expectKeyword(KeywordBy); err != nil {
		return nil, err
	}
	return p.parseOrderByClause(pos)
}

// tryParseTableOrderByClause parses the ORDER BY of a table engine, which gives
// the sorting key. Unlike the ORDER BY of a query it holds a single expression:
// a sorting key over several columns is written as a tuple.
func (p *Parser) tryParseTableOrderByClause(pos Pos) (*OrderByClause, error) {
	if !p.tryConsumeKeywords(KeywordOrder) {
		return nil, nil // nolint
	}

	if err := p.expectKeyword(KeywordBy); err != nil {
		return nil, err
	}

	sortingKey, err := p.parseOrderExpr(pos)
	if err != nil {
		return nil, err
	}
	return &OrderByClause{
		OrderPos: pos,
		ListEnd:  sortingKey.End(),
		Items:    []Expr{sortingKey},
	}, nil
}

func (p *Parser) parseOrderByClause(pos Pos) (*OrderByClause, error) {
	orderByListExpr := &OrderByClause{OrderPos: pos, ListEnd: pos}
	items := make([]Expr, 0)
	for {
		expr, err := p.parseOrderExpr(pos)
		if err != nil {
			return nil, err
		}
		if expr == nil {
			break
		}
		items = append(items, expr)

		if p.lexer.isEOF() {
			break
		}
		if token, consumeErr := p.tryConsumeTokenKind(TokenKindComma); consumeErr != nil {
			return nil, consumeErr
		} else if token == nil {
			break
		}
	}
	if len(items) > 0 {
		orderByListExpr.ListEnd = items[len(items)-1].End()
	}
	orderByListExpr.Items = items

	// Parse optional INTERPOLATE clause
	if p.matchKeyword(KeywordInterpolate) {
		interpolatePos := p.Pos()
		_ = p.lexer.consumeToken()
		interpolate, err := p.parseInterpolateClause(interpolatePos)
		if err != nil {
			return nil, err
		}
		orderByListExpr.Interpolate = interpolate
		orderByListExpr.ListEnd = interpolate.End()
	}

	return orderByListExpr, nil
}

func (p *Parser) parseOrderExpr(pos Pos) (*OrderExpr, error) {
	// parse column expr
	columnExpr, err := p.parseExpr(pos)
	if err != nil {
		return nil, err
	}

	var alias *Ident
	if p.matchKeyword(KeywordAs) {
		// It should be a subquery instead of an order by alias if the `AS` is followed by `SELECT` keyword.
		if nextToken, err := p.lexer.peekToken(); err == nil && nextToken != nil && nextToken.ToString() == KeywordSelect {
			return &OrderExpr{
				OrderPos: pos,
				Expr:     columnExpr,
			}, nil
		}
		// consume the `AS` keyword
		_ = p.lexer.consumeToken()
		// after AS the token can only be an alias name, reserved keyword or not
		alias, err = p.parseAnyKeyword()
		if err != nil {
			return nil, err
		}
	} else if p.matchKeyword(KeywordTtl) {
		return &OrderExpr{
			OrderPos: pos,
			Expr:     columnExpr,
		}, nil
	}

	direction := OrderDirectionNone
	switch {
	case p.matchKeyword(KeywordAsc), p.matchKeyword(KeywordAscending):
		direction = OrderDirectionAsc
		_ = p.lexer.consumeToken()
	case p.matchKeyword(KeywordDesc), p.matchKeyword(KeywordDescending):
		direction = OrderDirectionDesc
		_ = p.lexer.consumeToken()
	}

	// Parse optional WITH FILL clause
	var fill *Fill
	if p.tryConsumeKeywords(KeywordWith, KeywordFill) {
		fillPos := p.Pos()
		fill, err = p.parseFillClause(fillPos)
		if err != nil {
			return nil, err
		}
	}

	return &OrderExpr{
		OrderPos:  pos,
		Alias:     alias,
		Expr:      columnExpr,
		Direction: direction,
		Fill:      fill,
	}, nil
}

func (p *Parser) parseFillClause(fillPos Pos) (*Fill, error) {
	fill := &Fill{FillPos: fillPos}

	// Parse optional FROM clause
	if p.tryConsumeKeywords(KeywordFrom) {
		fromExpr, err := p.parseExpr(fillPos)
		if err != nil {
			return nil, err
		}
		fill.From = fromExpr
	}

	// Parse optional TO clause
	if p.tryConsumeKeywords(KeywordTo) {
		toExpr, err := p.parseExpr(fillPos)
		if err != nil {
			return nil, err
		}
		fill.To = toExpr
	}

	// Parse optional STEP clause
	if p.tryConsumeKeywords(KeywordStep) {
		stepExpr, err := p.parseExpr(fillPos)
		if err != nil {
			return nil, err
		}
		fill.Step = stepExpr
	}

	// Parse optional STALENESS clause
	if p.tryConsumeKeywords(KeywordStaleness) {
		stalenessExpr, err := p.parseExpr(fillPos)
		if err != nil {
			return nil, err
		}
		fill.Staleness = stalenessExpr
	}

	return fill, nil
}

func (p *Parser) parseInterpolateClause(interpolatePos Pos) (*InterpolateClause, error) {
	interpolate := &InterpolateClause{
		InterpolatePos: interpolatePos,
		ListEnd:        interpolatePos + Pos(len("INTERPOLATE")),
	}

	if token, consumeErr := p.tryConsumeTokenKind(TokenKindLParen); consumeErr != nil {
		return nil, consumeErr
	} else if token == nil {
		// INTERPOLATE without columns is valid
		return interpolate, nil
	}

	items := make([]*InterpolateItem, 0)
	for {
		column, err := p.parseIdent()
		if err != nil {
			return nil, err
		}

		item := &InterpolateItem{Column: column}

		if p.tryConsumeKeywords(KeywordAs) {
			expr, err := p.parseExpr(interpolatePos)
			if err != nil {
				return nil, err
			}
			item.Expr = expr
		}

		items = append(items, item)

		if token, consumeErr := p.tryConsumeTokenKind(TokenKindComma); consumeErr != nil {
			return nil, consumeErr
		} else if token == nil {
			break
		}
	}

	rparen, err := p.tryConsumeTokenKind(TokenKindRParen)
	if err != nil {
		return nil, err
	}
	if rparen == nil {
		return nil, fmt.Errorf("expected ')' after INTERPOLATE column list")
	}

	interpolate.Items = items
	interpolate.ListEnd = rparen.End

	return interpolate, nil
}

func (p *Parser) tryParseTTLClause(pos Pos, allowMultiValues bool) (*TTLClause, error) {
	if !p.tryConsumeKeywords(KeywordTtl) {
		return nil, nil // nolint
	}
	ttlExprList := &TTLClause{TTLPos: pos, ListEnd: pos}
	// accept the TTL keyword
	items, err := p.parseTTLClause(pos, allowMultiValues)
	if err != nil {
		return nil, err
	}
	if len(items) > 0 {
		ttlExprList.ListEnd = items[len(items)-1].End()
	}
	ttlExprList.Items = items
	return ttlExprList, nil
}

// parseTTLClause parses the TTL clause.
// allowMultiValues is used to determine whether to allow multiple TTL values.
func (p *Parser) parseTTLClause(pos Pos, allowMultiValues bool) ([]*TTLExpr, error) {
	items := make([]*TTLExpr, 0)
	expr, err := p.parseTTLExpr(pos)
	if err != nil {
		return nil, err
	}
	items = append(items, expr)
	for allowMultiValues && !p.lexer.isEOF() {
		token, consumeErr := p.tryConsumeTokenKind(TokenKindComma)
		if consumeErr != nil {
			return nil, consumeErr
		}
		if token == nil {
			break
		}
		expr, err = p.parseTTLExpr(pos)
		if err != nil {
			return nil, err
		}
		items = append(items, expr)
	}
	return items, nil
}

func (p *Parser) tryParseTTLPolicy(pos Pos) (*TTLPolicy, error) {
	var rule *TTLPolicyRule
	var where *WhereClause
	switch {
	case p.tryConsumeKeywords(KeywordTo):
		if p.tryConsumeKeywords(KeywordDisk) {
			value, err := p.parseString(p.Pos())
			if err != nil {
				return nil, err
			}
			rule = &TTLPolicyRule{RulePos: pos, ToDisk: value}
		} else if p.tryConsumeKeywords(KeywordVolume) {
			value, err := p.parseString(p.Pos())
			if err != nil {
				return nil, err
			}
			rule = &TTLPolicyRule{RulePos: pos, ToVolume: value}
		} else {
			return nil, fmt.Errorf("unexpected token: %q, expected DISK or VOLUME", p.currentTokenKind())
		}
	case p.matchKeyword(KeywordDelete), p.matchKeyword(KeywordRecompress):
		isDelete := p.matchKeyword(KeywordDelete)
		token := p.current()
		_ = p.lexer.consumeToken()
		action := &TTLPolicyRuleAction{
			ActionPos: token.Pos,
			ActionEnd: token.End,
			Action:    token.ToString(),
		}
		codec, err := p.tryParseCompressionCodecs(p.Pos())
		if err != nil {
			return nil, err
		}
		action.Codec = codec
		rule = &TTLPolicyRule{RulePos: pos, Action: action}
		// A TTL WHERE clause belongs only to the DELETE action; ClickHouse
		// rejects it after RECOMPRESS, TO DISK/VOLUME, and GROUP BY, so it
		// is left unconsumed for the statement parser in those cases.
		if isDelete {
			where, err = p.tryParseWhereClause(p.Pos())
			if err != nil {
				return nil, err
			}
		}
	case p.matchKeyword(KeywordGroup):
		groupBy, err := p.parseTTLPolicyGroupBy(pos)
		if err != nil {
			return nil, err
		}
		rule = groupBy
	default:
		return nil, nil // nolint
	}
	return &TTLPolicy{Item: rule, Where: where}, nil
}

// parseTTLPolicyGroupBy parses the TTL GROUP BY action: a plain key
// expression list, optionally followed by SET <col> = <expr> assignments.
//
// ClickHouse rejects the query-level GROUP BY forms (ALL,
// CUBE/ROLLUP/GROUPING SETS, WITH CUBE/ROLLUP/TOTALS) inside a TTL, so the
// keys are parsed directly as a list instead of reusing parseGroupByClause
// and then discarding those forms: building the clause from the expected
// shape keeps any future query-level GROUP BY sugar out of the TTL grammar
// as well.
func (p *Parser) parseTTLPolicyGroupBy(pos Pos) (*TTLPolicyRule, error) {
	if err := p.expectKeyword(KeywordGroup); err != nil {
		return nil, err
	}
	if err := p.expectKeyword(KeywordBy); err != nil {
		return nil, err
	}
	keys := &ColumnExprList{ListPos: p.Pos()}
	for {
		var key Expr
		var err error
		if p.matchTokenKind(TokenKindKeyword) {
			// Bare keywords (e.g. ALL) are valid TTL GROUP BY keys even
			// when followed by SET or a closing engine clause;
			// parseColumnExpr only reads a keyword as an identifier for a
			// narrower lookahead, so fall back to it when an expression
			// cannot start here.
			savedState := p.lexer.saveState()
			key, err = p.parseExpr(p.Pos())
			if err != nil {
				p.lexer.restoreState(savedState)
				key, err = p.parseAnyKeyword()
			}
		} else {
			key, err = p.parseExpr(p.Pos())
		}
		if err != nil {
			return nil, err
		}
		keys.Items = append(keys.Items, key)
		keys.ListEnd = key.End()
		if token, consumeErr := p.tryConsumeTokenKind(TokenKindComma); consumeErr != nil {
			return nil, consumeErr
		} else if token == nil {
			break
		}
	}
	rule := &TTLPolicyRule{
		RulePos: pos,
		GroupBy: &GroupByClause{
			GroupByPos: pos,
			GroupByEnd: keys.End(),
			Expr:       keys,
		},
	}
	if p.tryConsumeKeywords(KeywordSet) {
		set, err := p.parseTTLPolicySet(p.Pos())
		if err != nil {
			return nil, err
		}
		rule.Set = append(rule.Set, set)
		for {
			// A comma either continues the SET assignment list or starts
			// the next TTL expression of a multi-value TTL clause; consume
			// it and probe for another assignment, rolling both back when
			// none follows so parseTTLClause can treat the comma as a rule
			// separator.
			savedState := p.lexer.saveState()
			if token, consumeErr := p.tryConsumeTokenKind(TokenKindComma); consumeErr != nil {
				return nil, consumeErr
			} else if token == nil {
				break
			}
			set, err := p.parseTTLPolicySet(p.Pos())
			if err != nil {
				p.lexer.restoreState(savedState)
				break
			}
			rule.Set = append(rule.Set, set)
		}
	}
	return rule, nil
}

// parseTTLPolicySet parses one TTL SET assignment: <col> = <expr>.
// Unlike parseUpdateAssignment, the right-hand side is read with full
// expression precedence: a TTL SET has no trailing clause like the IN
// PARTITION that bounds an ALTER TABLE UPDATE assignment, so expressions
// such as `SET x = max(y) > 0` are valid here.
func (p *Parser) parseTTLPolicySet(pos Pos) (*UpdateAssignment, error) {
	column, err := p.ParseNestedIdentifier(p.Pos())
	if err != nil {
		return nil, err
	}
	if err := p.expectTokenKind(TokenKindSingleEQ); err != nil {
		return nil, err
	}
	expr, err := p.parseExpr(p.Pos())
	if err != nil {
		return nil, err
	}
	return &UpdateAssignment{
		AssignmentPos: pos,
		Column:        column,
		Expr:          expr,
	}, nil
}

func (p *Parser) parseTTLExpr(pos Pos) (*TTLExpr, error) {
	columnExpr, err := p.parseExpr(pos)
	if err != nil {
		return nil, err
	}
	policy, err := p.tryParseTTLPolicy(p.Pos())
	if err != nil {
		return nil, err
	}
	return &TTLExpr{
		TTLPos: pos,
		Expr:   columnExpr,
		Policy: policy,
	}, nil
}

func (p *Parser) tryParseSampleByClause(pos Pos) (*SampleByClause, error) {
	if !p.tryConsumeKeywords(KeywordSample) {
		return nil, nil // nolint
	}

	if err := p.expectKeyword(KeywordBy); err != nil {
		return nil, err
	}

	// parse sample by expr
	columnExpr, err := p.parseExpr(p.Pos())
	if err != nil {
		return nil, err
	}
	return &SampleByClause{
		SamplePos: pos,
		Expr:      columnExpr,
	}, nil
}

func (p *Parser) tryParseSettingsClause(pos Pos) (*SettingsClause, error) {
	if !p.tryConsumeKeywords(KeywordSettings) {
		return nil, nil // nolint
	}
	return p.parseSettingsClause(pos)
}

func (p *Parser) parseSettingsClause(pos Pos) (*SettingsClause, error) {
	settings := &SettingsClause{SettingsPos: pos, ListEnd: pos}
	items, err := p.parseSettingsList(p.Pos())
	if err != nil {
		return nil, err
	}

	if len(items) == 0 {
		return nil, fmt.Errorf("settings list is empty")
	}
	settings.ListEnd = items[len(items)-1].End()
	settings.Items = items
	return settings, nil
}

func (p *Parser) parseSettingsList(pos Pos) ([]*SettingExpr, error) {
	items := make([]*SettingExpr, 0)
	expr, err := p.parseSettingsExpr(pos)
	if err != nil {
		return nil, err
	}
	items = append(items, expr)
	for {
		token, consumeErr := p.tryConsumeTokenKind(TokenKindComma)
		if consumeErr != nil {
			return nil, consumeErr
		}
		if token == nil {
			break
		}
		expr, err = p.parseSettingsExpr(p.Pos())
		if err != nil {
			return nil, err
		}
		items = append(items, expr)
	}
	return items, nil
}

func (p *Parser) parseSettingsExpr(pos Pos) (*SettingExpr, error) {
	ident, err := p.parseIdent()
	if err != nil {
		return nil, err
	}

	if err := p.expectTokenKind(TokenKindSingleEQ); err != nil {
		return nil, err
	}

	var expr Expr
	switch {
	case p.matchTokenKind(TokenKindInt):
		number, err := p.parseNumber(p.Pos())
		if err != nil {
			return nil, err
		}
		expr = number
	case p.matchTokenKind(TokenKindString):
		str, err := p.parseString(p.Pos())
		expr = str
		if err != nil {
			return nil, err
		}
	case p.matchTokenKind(TokenKindLBrace):
		m, err := p.parseMapLiteral(p.Pos())
		if err != nil {
			return nil, err
		}
		expr = m
	case p.matchKeyword(KeywordTrue), p.matchKeyword(KeywordFalse):
		// Handle TRUE/FALSE keywords as boolean literals
		curToken := p.current()
		_ = p.lexer.consumeToken()
		expr = &BoolLiteral{
			LiteralPos: curToken.Pos,
			LiteralEnd: curToken.End,
			Literal:    curToken.String,
		}
	default:
		value, err := p.parseExpr(p.Pos())
		if err != nil {
			return nil, fmt.Errorf("invalid setting value: %w", err)
		}
		expr = value
	}

	return &SettingExpr{
		SettingsPos: pos,
		Name:        ident,
		Expr:        expr,
	}, nil
}

func (p *Parser) parseDestinationClause(pos Pos) (*DestinationClause, error) {
	if err := p.expectKeyword(KeywordTo); err != nil {
		return nil, err
	}

	tableIdentifier, err := p.parseTableIdentifier(p.Pos())
	if err != nil {
		return nil, err
	}
	return &DestinationClause{
		ToPos:           pos,
		TableIdentifier: tableIdentifier,
	}, nil
}

func (p *Parser) tryParseEngineExpr(pos Pos) (*EngineExpr, error) {
	if !p.matchKeyword(KeywordEngine) {
		return nil, nil // nolint
	}
	return p.parseEngineExpr(pos)
}

func (p *Parser) parseEngineExpr(pos Pos) (*EngineExpr, error) {
	if err := p.expectKeyword(KeywordEngine); err != nil {
		return nil, err
	}
	if _, err := p.tryConsumeTokenKind(TokenKindSingleEQ); err != nil {
		return nil, err
	}

	engineExpr := &EngineExpr{EnginePos: pos}
	var engineEnd Pos
	switch {
	case p.matchTokenKind(TokenKindIdent):
		ident, err := p.parseIdent()
		if err != nil {
			return nil, err
		}
		engineExpr.Name = ident.Name
		engineEnd = ident.End()
		if p.matchTokenKind(TokenKindLParen) {
			params, err := p.parseFunctionParams(p.Pos())
			if err != nil {
				return nil, err
			}
			engineExpr.Params = params
			engineExpr.EngineEnd = params.End()
		}
	default:
		return nil, fmt.Errorf("unexpected token: %s", p.currentTokenKind())
	}

	for !p.lexer.isEOF() {
		switch {
		case p.matchKeyword(KeywordOrder):
			orderBy, err := p.tryParseTableOrderByClause(p.Pos())
			if err != nil {
				return nil, err
			}
			engineExpr.OrderBy = orderBy
			engineEnd = orderBy.End()
		case p.matchKeyword(KeywordPartition):
			partitionBy, err := p.tryParsePartitionByClause(p.Pos())
			if err != nil {
				return nil, err
			}
			engineExpr.PartitionBy = partitionBy
			engineEnd = partitionBy.End()
		case p.matchKeyword(KeywordPrimary):
			primaryKey, err := p.tryParsePrimaryKeyClause(p.Pos())
			if err != nil {
				return nil, err
			}
			engineExpr.PrimaryKey = primaryKey
			engineEnd = primaryKey.End()
		case p.matchKeyword(KeywordSample):
			sampleBy, err := p.tryParseSampleByClause(p.Pos())
			if err != nil {
				return nil, err
			}
			engineExpr.SampleBy = sampleBy
			engineEnd = sampleBy.End()
		case p.matchKeyword(KeywordTtl):
			ttl, err := p.tryParseTTLClause(p.Pos(), true)
			if err != nil {
				return nil, err
			}
			engineExpr.TTL = ttl
			engineEnd = ttl.End()
		case p.matchKeyword(KeywordSettings):
			settingsClause, err := p.tryParseSettingsClause(p.Pos())
			if err != nil {
				return nil, err
			}
			engineExpr.Settings = settingsClause
			engineEnd = settingsClause.End()
		default:
			engineExpr.EngineEnd = engineEnd
			return engineExpr, nil
		}
	}
	engineExpr.EngineEnd = engineEnd
	return engineExpr, nil
}

func (p *Parser) parseStmt(pos Pos) (Expr, error) {
	var err error
	var expr Expr
	switch {
	case p.matchKeyword(KeywordCreate),
		p.matchKeyword(KeywordAttach),
		p.matchKeyword(KeywordAlter),
		p.matchKeyword(KeywordDrop),
		p.matchKeyword(KeywordDetach),
		p.matchKeyword(KeywordTruncate),
		p.matchKeyword(KeywordRename):
		expr, err = p.parseDDL(pos)
	case p.matchKeyword(KeywordSelect), p.matchKeyword(KeywordWith), p.matchTokenKind(TokenKindLParen):
		expr, err = p.parseSelectQuery(pos)
	case p.matchKeyword(KeywordDelete):
		expr, err = p.parseDeleteClause(pos)
	case p.matchKeyword(KeywordInsert):
		expr, err = p.parseInsertStmt(p.Pos())
	case p.matchKeyword(KeywordUse):
		expr, err = p.parseUseStmt(pos)
	case p.matchKeyword(KeywordSet):
		expr, err = p.parseSetStmt(pos)
	case p.matchKeyword(KeywordSettings):
		expr, err = p.parseSettingsStmt(pos)
	case p.matchKeyword(KeywordSystem):
		expr, err = p.parseSystemStmt(pos)
	case p.matchKeyword(KeywordOptimize):
		expr, err = p.parseOptimizeStmt(pos)
	case p.matchKeyword(KeywordCheck):
		expr, err = p.parseCheckStmt(pos)
	case p.matchKeyword(KeywordExplain):
		expr, err = p.parseExplainStmt(pos)
	case p.matchKeyword(KeywordGrant):
		expr, err = p.parseGrantPrivilegeStmt(pos)
	case p.matchKeyword(KeywordShow):
		expr, err = p.parseShowWithPolicies(pos)
	case p.matchKeyword(KeywordDesc), p.matchKeyword(KeywordDescribe):
		expr, err = p.parseDescribeStmt(pos)
	default:
		if p.current() == nil {
			return nil, errors.New("unexpected end of input")
		}
		return nil, fmt.Errorf("unexpected token: %q", p.currentTokenString())
	}
	if err != nil {
		return nil, err
	}
	_, err = p.tryParseFormat(p.Pos())
	if err != nil {
		return nil, err
	}

	// Statement can be terminated by ';' or EOF
	if p.current() != nil && !p.matchTokenKind(";") {
		return nil, fmt.Errorf("<EOF> or ';' was expected, but got: %q", p.currentTokenString())
	}
	return expr, nil
}

func (p *Parser) ParseStmts() ([]Expr, error) {
	var stmts []Expr
	for {
		if err := p.lexer.consumeToken(); err != nil {
			return nil, p.wrapError(err)
		}
		if p.current() == nil {
			break
		}
		if p.matchTokenKind(";") {
			continue
		}
		stmt, err := p.parseStmt(p.Pos())
		if err != nil {
			return nil, p.wrapError(err)
		}
		stmts = append(stmts, stmt)
	}
	return stmts, nil
}

func (p *Parser) parseUseStmt(pos Pos) (*UseStmt, error) {
	if err := p.expectKeyword(KeywordUse); err != nil {
		return nil, err
	}

	database, err := p.parseIdent()
	if err != nil {
		return nil, err
	}

	return &UseStmt{
		UsePos:       pos,
		Database:     database,
		StatementEnd: database.End(),
	}, nil
}

func (p *Parser) parseShowStmt(pos Pos) (*ShowStmt, error) {
	if err := p.expectKeyword(KeywordShow); err != nil {
		return nil, err
	}

	var showType string
	var target *TableIdentifier
	var database *Ident
	var clusterName Expr
	var err error

	// EXTENDED, FULL, TEMPORARY and CHANGED come before the object being shown.
	var modifiers []string
	for p.matchOneOfKeywords(KeywordExtended, KeywordFull, KeywordTemporary, KeywordChanged) {
		modifiers = append(modifiers, strings.ToUpper(p.current().String))
		_ = p.lexer.consumeToken()
	}

	// Parse the type of SHOW statement
	switch {
	case p.matchKeyword(KeywordCreate) && !p.peekKeyword(KeywordTable):
		// SHOW CREATE [TEMPORARY TABLE | VIEW | DICTIONARY | DATABASE] name; with no kind it is a table
		if showType, target, err = p.parseShowCreate(); err != nil {
			return nil, err
		}

	case p.matchKeyword(KeywordCreate):
		// SHOW CREATE TABLE table_name
		showType = "CREATE"
		_ = p.lexer.consumeToken()

		if err := p.expectKeyword(KeywordTable); err != nil {
			return nil, err
		}
		showType += " TABLE"

		tableIdent, err := p.parseTableIdentifier(p.Pos())
		if err != nil {
			return nil, err
		}
		target = tableIdent

	case p.matchKeyword(KeywordDatabases):
		// SHOW DATABASES [optional clauses]
		showType = "DATABASES"
		_ = p.lexer.consumeToken()

	case p.matchKeyword(KeywordTables):
		// SHOW TABLES
		showType = "TABLES"
		_ = p.lexer.consumeToken()

	case strings.EqualFold(p.currentTokenString(), "ACCESS"):
		// SHOW ACCESS has no arguments or optional clauses.
		showType = "ACCESS"
		_ = p.lexer.consumeToken()

	case p.matchOneOfKeywords(KeywordDictionaries, KeywordClusters, KeywordSettings, KeywordMerges, KeywordFunctions,
		KeywordProcesslist, KeywordEngines, KeywordPrivileges):
		showType = strings.ToUpper(p.current().String)
		_ = p.lexer.consumeToken()

	case p.matchKeyword(KeywordCluster):
		showType = KeywordCluster
		_ = p.lexer.consumeToken()
		if p.matchTokenKind(TokenKindString) {
			clusterName, err = p.parseString(p.Pos())
		} else {
			clusterName, err = p.parseIdent()
		}
		if err != nil {
			return nil, err
		}

	case p.matchOneOfKeywords(KeywordColumns, KeywordFields, KeywordIndexes, KeywordIndex, KeywordKeys):
		// SHOW COLUMNS | INDEXES FROM | IN table [FROM | IN database]
		showType = strings.ToUpper(p.current().String)
		_ = p.lexer.consumeToken()
		if target, database, err = p.parseShowTable(showType); err != nil {
			return nil, err
		}

	default:
		return nil, fmt.Errorf("expected a SHOW target such as CREATE, DATABASES, TABLES or COLUMNS, got %q", p.currentTokenString())
	}

	if err = checkShowModifiers(showType, modifiers); err != nil {
		return nil, err
	}

	stmt := &ShowStmt{
		ShowPos:     pos,
		ShowType:    showType,
		Target:      target,
		Modifiers:   modifiers,
		Database:    database,
		ClusterName: clusterName,
	}

	// Parse the optional clauses the kind of SHOW takes
	clauses := showClausesOf(showType)
	if clauses != (showClauses{}) {
		if clauses.from {
			if stmt.Database, err = p.tryParseShowDatabase(); err != nil {
				return nil, err
			}
		}

		// Parse [[NOT] LIKE | ILIKE '<pattern>']
		if clauses.notLike && p.matchKeyword(KeywordNot) {
			stmt.NotLike = true
			_ = p.lexer.consumeToken()
		}

		if clauses.like && (p.matchKeyword(KeywordLike) || p.matchKeyword(KeywordIlike)) {
			if p.matchKeyword(KeywordLike) {
				stmt.LikeType = "LIKE"
			} else {
				stmt.LikeType = "ILIKE"
			}
			_ = p.lexer.consumeToken()

			// The pattern is a string literal
			pattern, err := p.parseString(p.Pos())
			if err != nil {
				return nil, err
			}
			stmt.LikePattern = pattern
		} else if stmt.NotLike {
			return nil, fmt.Errorf("expected LIKE or ILIKE after NOT, got %q", p.currentTokenString())
		}
		if showType == KeywordSettings && stmt.LikePattern == nil {
			return nil, fmt.Errorf("expected LIKE or ILIKE after SHOW SETTINGS, got %q", p.currentTokenString())
		}

		// Parse [WHERE <condition>], which replaces LIKE
		if clauses.where && stmt.LikePattern == nil && p.tryConsumeKeywords(KeywordWhere) {
			where, err := p.parseExpr(p.Pos())
			if err != nil {
				return nil, err
			}
			stmt.Where = where
		}

		// Parse [LIMIT <N>]
		if clauses.limit && p.matchKeyword(KeywordLimit) {
			_ = p.lexer.consumeToken()
			limit, err := p.parseExpr(p.Pos())
			if err != nil {
				return nil, err
			}
			stmt.Limit = limit
		}

		// Parse [INTO OUTFILE filename]
		if p.matchKeyword(KeywordInto) {
			_ = p.lexer.consumeToken()
			if err := p.expectKeyword(KeywordOutfile); err != nil {
				return nil, err
			}

			// Parse filename as a string literal
			outFile, err := p.parseString(p.Pos())
			if err != nil {
				return nil, err
			}
			stmt.OutFile = outFile
		}

		// Parse [FORMAT format]
		if p.matchKeyword(KeywordFormat) {
			_ = p.lexer.consumeToken()

			// Format can be an identifier or a string
			if p.matchTokenKind(TokenKindString) {
				format, err := p.parseString(p.Pos())
				if err != nil {
					return nil, err
				}
				stmt.Format = format
			} else if p.matchTokenKind(TokenKindIdent) {
				// Handle format as identifier (like JSON, CSV, etc.)
				token := p.current()
				_ = p.lexer.consumeToken()
				stmt.Format = &StringLiteral{
					LiteralPos: token.Pos,
					LiteralEnd: token.End,
					Literal:    token.String,
				}
			} else {
				return nil, fmt.Errorf("expected format specification after FORMAT, got %q", p.currentTokenString())
			}
		}
	}

	// Set statement end position
	stmt.StatementEnd = p.End()

	return stmt, nil
}

// showClauses are the optional clauses a kind of SHOW takes after its object, in the order they are written.
type showClauses struct {
	from    bool // FROM | IN database
	notLike bool // NOT before LIKE | ILIKE
	like    bool // LIKE | ILIKE pattern
	where   bool // WHERE condition, as an alternative to LIKE
	limit   bool // LIMIT n
}

func showClausesOf(showType string) showClauses {
	switch showType {
	case KeywordDatabases, KeywordClusters, KeywordMerges:
		return showClauses{notLike: true, like: true, limit: true}
	case KeywordTables, KeywordDictionaries:
		return showClauses{from: true, notLike: true, like: true, where: true, limit: true}
	case KeywordColumns, KeywordFields:
		return showClauses{notLike: true, like: true, where: true, limit: true}
	case KeywordIndexes, KeywordIndex, KeywordKeys:
		return showClauses{where: true}
	case KeywordSettings, KeywordFunctions:
		return showClauses{like: true}
	}
	return showClauses{}
}

// checkShowModifiers checks that the modifiers before the object are ones its kind of SHOW takes, in the order
// they must be written, for example SHOW [FULL] [TEMPORARY] TABLES, SHOW [EXTENDED] [FULL] COLUMNS, SHOW [EXTENDED] INDEXES
// and SHOW [CHANGED] SETTINGS. The kinds that are not listed (PROCESSLIST, FUNCTIONS and so on) take none.
func checkShowModifiers(showType string, modifiers []string) error {
	var allowed []string
	switch showType {
	case KeywordTables:
		allowed = []string{KeywordFull, KeywordTemporary}
	case KeywordDatabases, KeywordDictionaries, KeywordClusters, KeywordCluster, KeywordMerges:
		allowed = []string{KeywordFull}
	case KeywordColumns, KeywordFields:
		allowed = []string{KeywordExtended, KeywordFull}
	case KeywordIndexes, KeywordIndex, KeywordKeys:
		allowed = []string{KeywordExtended}
	case KeywordSettings:
		allowed = []string{KeywordFull, KeywordChanged}
	}
	next := 0
	for _, modifier := range modifiers {
		for next < len(allowed) && allowed[next] != modifier {
			next++
		}
		if next == len(allowed) {
			return fmt.Errorf("SHOW %s does not take %s here", showType, modifier)
		}
		next++
	}
	return nil
}

// parseShowCreate parses CREATE [TEMPORARY TABLE | VIEW | DICTIONARY | DATABASE] name, the forms other than
// CREATE TABLE. With no kind it is a table.
func (p *Parser) parseShowCreate() (string, *TableIdentifier, error) {
	showType := KeywordCreate
	_ = p.lexer.consumeToken()

	switch {
	case p.tryConsumeKeywords(KeywordTemporary):
		showType += " " + KeywordTemporary
		if p.tryConsumeKeywords(KeywordTable) {
			showType += " " + KeywordTable
		}
	case p.matchOneOfKeywords(KeywordView, KeywordDictionary):
		showType += " " + strings.ToUpper(p.current().String)
		_ = p.lexer.consumeToken()
	case p.matchKeyword(KeywordDatabase):
		showType += " " + KeywordDatabase
		_ = p.lexer.consumeToken()
		name, err := p.parseIdent()
		if err != nil {
			return "", nil, err
		}
		return showType, &TableIdentifier{Table: name}, nil
	}

	table, err := p.parseTableIdentifier(p.Pos())
	return showType, table, err
}

// parseShowTable parses the FROM | IN table [FROM | IN database] of SHOW COLUMNS and SHOW INDEXES.
func (p *Parser) parseShowTable(showType string) (*TableIdentifier, *Ident, error) {
	if !p.matchOneOfKeywords(KeywordFrom, KeywordIn) {
		return nil, nil, fmt.Errorf("expected FROM or IN after SHOW %s, got %q", showType, p.currentTokenString())
	}
	_ = p.lexer.consumeToken()
	table, err := p.parseTableIdentifier(p.Pos())
	if err != nil {
		return nil, nil, err
	}
	database, err := p.tryParseShowDatabase()
	return table, database, err
}

// tryParseShowDatabase parses FROM | IN database.
func (p *Parser) tryParseShowDatabase() (*Ident, error) {
	if !p.matchOneOfKeywords(KeywordFrom, KeywordIn) {
		return nil, nil
	}
	_ = p.lexer.consumeToken()
	return p.parseIdent()
}

func (p *Parser) parseDescribeStmt(pos Pos) (*DescribeStmt, error) {
	// DESC and DESCRIBE are both supported
	if !p.matchKeyword(KeywordDesc) && !p.matchKeyword(KeywordDescribe) {
		return nil, fmt.Errorf("expected DESC or DESCRIBE")
	}
	_ = p.lexer.consumeToken()

	// TABLE keyword is optional after DESC/DESCRIBE
	var describeType string
	if p.matchKeyword(KeywordTable) {
		_ = p.lexer.consumeToken()
		describeType = "TABLE"
	}

	tableIdent, err := p.parseTableIdentifier(p.Pos())
	if err != nil {
		return nil, err
	}

	return &DescribeStmt{
		DescribePos:  pos,
		StatementEnd: tableIdent.End(),
		DescribeType: describeType,
		Target:       tableIdent,
	}, nil
}

// syntax: TRUNCATE (DATABASE | ALL? TABLES FROM) (IF EXISTS)? ident ((NOT)? (LIKE | ILIKE) string)? clusterClause?
// (SYNC | NO DELAY)?;
func (p *Parser) parseTruncateDatabase(pos Pos) (*TruncateDatabase, error) {
	if err := p.expectKeyword(KeywordTruncate); err != nil {
		return nil, err
	}

	var form string
	switch {
	case p.tryConsumeKeywords(KeywordDatabase):
		form = KeywordDatabase
	case p.tryConsumeKeywords(KeywordAll, KeywordTables, KeywordFrom):
		form = KeywordAll + " " + KeywordTables + " " + KeywordFrom
	case p.tryConsumeKeywords(KeywordTables, KeywordFrom):
		form = KeywordTables + " " + KeywordFrom
	default:
		return nil, fmt.Errorf("expected DATABASE, TABLES FROM or ALL TABLES FROM, got %s", p.currentTokenKind())
	}

	ifExists, err := p.tryParseIfExists()
	if err != nil {
		return nil, err
	}
	name, err := p.parseIdent()
	if err != nil {
		return nil, err
	}
	statementEnd := name.End()

	// [[NOT] LIKE | ILIKE pattern] only goes with the TABLES forms.
	var notLike bool
	var likeType string
	var likePattern Expr
	if form != KeywordDatabase {
		notLike = p.tryConsumeKeywords(KeywordNot)
		if p.matchOneOfKeywords(KeywordLike, KeywordIlike) {
			likeType = strings.ToUpper(p.current().String)
			_ = p.lexer.consumeToken()
			if likePattern, err = p.parseString(p.Pos()); err != nil {
				return nil, err
			}
			statementEnd = likePattern.End()
		} else if notLike {
			return nil, fmt.Errorf("expected LIKE or ILIKE after NOT, got %s", p.currentTokenKind())
		}
	}

	onCluster, err := p.tryParseClusterClause(p.Pos())
	if err != nil {
		return nil, err
	}
	if onCluster != nil {
		statementEnd = onCluster.End()
	}
	modifier, err := p.tryParseModifier()
	if err != nil {
		return nil, err
	}
	if modifier != "" {
		statementEnd = p.Pos()
	}

	return &TruncateDatabase{
		TruncatePos:  pos,
		StatementEnd: statementEnd,
		Form:         form,
		IfExists:     ifExists,
		Name:         name,
		NotLike:      notLike,
		LikeType:     likeType,
		LikePattern:  likePattern,
		OnCluster:    onCluster,
		Modifier:     modifier,
	}, nil
}

// syntax: TRUNCATE TEMPORARY? (TABLE | VIEW | DICTIONARY)? (IF EXISTS)? tableIdentifier clusterClause? (SYNC | NO DELAY)?;
func (p *Parser) parseTruncateTable(pos Pos) (*TruncateTable, error) {
	if err := p.expectKeyword(KeywordTruncate); err != nil {
		return nil, err
	}

	isTemporary := p.tryConsumeKeywords(KeywordTemporary)

	// The object keyword is optional: TRUNCATE t is TRUNCATE TABLE t.
	var target string
	if p.matchOneOfKeywords(KeywordView, KeywordDictionary) {
		target = strings.ToUpper(p.current().String)
		_ = p.lexer.consumeToken()
	} else {
		_ = p.tryConsumeKeywords(KeywordTable)
	}

	ifExists, err := p.tryParseIfExists()
	if err != nil {
		return nil, err
	}

	tableName, err := p.parseTableIdentifier(p.Pos())
	if err != nil {
		return nil, err
	}

	onCluster, err := p.tryParseClusterClause(p.Pos())
	if err != nil {
		return nil, err
	}

	modifier, err := p.tryParseModifier()
	if err != nil {
		return nil, err
	}

	truncateTable := &TruncateTable{
		TruncatePos:  pos,
		IsTemporary:  isTemporary,
		IfExists:     ifExists,
		Name:         tableName,
		OnCluster:    onCluster,
		StatementEnd: tableName.End(),
		Target:       target,
		Modifier:     modifier,
	}

	if onCluster != nil {
		truncateTable.StatementEnd = onCluster.End()
	}
	if modifier != "" {
		truncateTable.StatementEnd = p.Pos()
	}

	return truncateTable, nil
}

func (p *Parser) parseDeleteClause(pos Pos) (*DeleteClause, error) {
	if err := p.expectKeyword(KeywordDelete); err != nil {
		return nil, err
	}
	if err := p.expectKeyword(KeywordFrom); err != nil {
		return nil, err
	}
	tableIdentifier, err := p.parseTableIdentifier(p.Pos())
	if err != nil {
		return nil, err
	}
	onCluster, err := p.tryParseClusterClause(p.Pos())
	if err != nil {
		return nil, err
	}

	if err := p.expectKeyword(KeywordWhere); err != nil {
		return nil, err
	}
	whereExpr, err := p.parseExpr(p.Pos())
	if err != nil {
		return nil, err
	}

	return &DeleteClause{
		DeletePos: pos,
		Table:     tableIdentifier,
		OnCluster: onCluster,
		WhereExpr: whereExpr,
	}, nil
}

func (p *Parser) parseColumnNamesExpr(pos Pos) (*ColumnNamesExpr, error) {
	if err := p.expectTokenKind(TokenKindLParen); err != nil {
		return nil, err
	}

	var columnNames []NestedIdentifier
	for !p.lexer.isEOF() {
		token, consumeErr := p.tryConsumeTokenKind(TokenKindRParen)
		if consumeErr != nil {
			return nil, consumeErr
		}
		if token != nil {
			break
		}
		name, err := p.ParseNestedIdentifier(p.Pos())
		if err != nil {
			return nil, err
		}

		columnNames = append(columnNames, *name)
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
	return &ColumnNamesExpr{
		LeftParenPos:  pos,
		RightParenPos: rightParenPos,
		ColumnNames:   columnNames,
	}, nil
}

func (p *Parser) parseTypedPlaceholder(pos Pos) (Expr, error) {
	if err := p.expectTokenKind(TokenKindLBrace); err != nil {
		return nil, err
	}

	name, err := p.parseIdent()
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

	if err := p.expectTokenKind(TokenKindRBrace); err != nil {
		return nil, err
	}
	return &TypedPlaceholder{
		LeftBracePos:  pos,
		RightBracePos: p.Pos(),
		Name:          name,
		Type:          columnType,
	}, nil
}

func (p *Parser) parseAssignmentValues(pos Pos) (*AssignmentValues, error) {
	if err := p.expectTokenKind(TokenKindLParen); err != nil {
		return nil, err
	}

	var value Expr
	var err error
	values := make([]Expr, 0)
	for !p.lexer.isEOF() {
		token, consumeErr := p.tryConsumeTokenKind(TokenKindRParen)
		if consumeErr != nil {
			return nil, consumeErr
		}
		if token != nil {
			break
		}
		switch {
		case p.matchTokenKind(TokenKindLParen):
			value, err = p.parseAssignmentValues(p.Pos())
		case p.matchTokenKind(TokenKindLBrace):
			// placeholder with type, e.g. {a :Int32}, {b :DateTime(6)}
			value, err = p.parseTypedPlaceholder(p.Pos())
		default:
			value, err = p.parseExpr(p.Pos())
		}
		if err != nil {
			return nil, err
		}
		values = append(values, value)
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

	return &AssignmentValues{
		LeftParenPos:  pos,
		RightParenPos: rightParenPos,
		Values:        values,
	}, nil
}

func (p *Parser) parseInsertStmt(pos Pos) (*InsertStmt, error) {
	if err := p.expectKeyword(KeywordInsert); err != nil {
		return nil, err
	}
	if err := p.expectKeyword(KeywordInto); err != nil {
		return nil, err
	}

	insertExpr := &InsertStmt{InsertPos: pos}
	insertExpr.HasTableKeyword = p.tryConsumeKeywords(KeywordTable)

	var table Expr
	var err error
	if p.tryConsumeKeywords(KeywordFunction) {
		table, err = p.parseFunctionExpr(p.Pos())
	} else {
		table, err = p.parseTableIdentifier(p.Pos())
	}
	if err != nil {
		return nil, err
	}
	insertExpr.Table = table

	if p.matchTokenKind(TokenKindLParen) && !p.parenOpensQuery() {
		// parse column names
		insertExpr.ColumnNames, err = p.parseColumnNamesExpr(p.Pos())
		if err != nil {
			return nil, err
		}
	}

	// A column list after the function was read as a second argument list; PARTITION BY comes before it.
	if function, isFunction := table.(*FunctionExpr); isFunction && function.Params.ColumnArgList == nil {
		insertExpr.PartitionBy, err = p.tryParsePartitionByClause(p.Pos())
		if err != nil {
			return nil, err
		}
	}
	insertExpr.Settings, err = p.tryParseSettingsClause(p.Pos())
	if err != nil {
		return nil, err
	}

	switch {
	case p.matchKeyword(KeywordFormat):
		insertExpr.Format, err = p.parseFormat(p.Pos())
	case p.matchKeyword(KeywordValues):
		// consume VALUES keyword
		_ = p.lexer.consumeToken()
		values := make([]*AssignmentValues, 0)
		for !p.lexer.isEOF() {
			value, err := p.parseAssignmentValues(p.Pos())
			if err != nil {
				return nil, err
			}
			values = append(values, value)
			if token, consumeErr := p.tryConsumeTokenKind(TokenKindComma); consumeErr != nil {
				return nil, consumeErr
			} else if token == nil {
				break
			}
		}
		insertExpr.Values = values
	case p.matchKeyword(KeywordSelect), p.matchKeyword(KeywordWith), p.matchTokenKind(TokenKindLParen):
		insertExpr.SelectExpr, err = p.parseSelectQuery(p.Pos())
	default:
		// do nothing, except that the clauses before the data need it
		if insertExpr.Settings != nil || insertExpr.PartitionBy != nil {
			return nil, fmt.Errorf("expected VALUES, FORMAT or SELECT after the INSERT clauses, got %s", p.currentTokenKind())
		}
	}

	if err != nil {
		return nil, err
	}
	return insertExpr, nil
}

// parenOpensQuery reports whether the ( under the cursor starts a subquery
// (INSERT INTO t (SELECT 1)) rather than a column list.
func (p *Parser) parenOpensQuery() bool {
	return p.peekKeyword(KeywordSelect) || p.peekKeyword(KeywordWith) || p.peekTokenKind(TokenKindLParen)
}

func (p *Parser) parseRenameStmt(pos Pos) (*RenameStmt, error) {
	if err := p.expectKeyword(KeywordRename); err != nil {
		return nil, err
	}

	renameTarget := KeywordTable
	switch {
	case p.tryConsumeKeywords(KeywordDictionary):
		renameTarget = KeywordDictionary
	case p.tryConsumeKeywords(KeywordDatabase):
		renameTarget = KeywordDatabase
	default:
		if err := p.expectKeyword(KeywordTable); err != nil {
			return nil, err
		}
	}

	targetPair, err := p.parseTargetPair(p.Pos())
	if err != nil {
		return nil, err
	}
	tablePairList := []*TargetPair{targetPair}
	for {
		token, consumeErr := p.tryConsumeTokenKind(TokenKindComma)
		if consumeErr != nil {
			return nil, consumeErr
		}
		if token == nil {
			break
		}
		tablePair, err := p.parseTargetPair(p.Pos())
		if err != nil {
			return nil, err
		}
		tablePairList = append(tablePairList, tablePair)
	}

	renameStmt := &RenameStmt{
		RenamePos:    pos,
		StatementEnd: tablePairList[len(tablePairList)-1].End(),

		RenameTarget:   renameTarget,
		TargetPairList: tablePairList,
	}

	onCluster, err := p.tryParseClusterClause(p.Pos())
	if err != nil {
		return nil, err
	}
	if onCluster != nil {
		renameStmt.OnCluster = onCluster
		renameStmt.StatementEnd = onCluster.End()
	}

	return renameStmt, nil
}

func (p *Parser) parseTargetPair(_ Pos) (*TargetPair, error) {
	oldTable, err := p.parseTableIdentifier(p.Pos())
	if err != nil {
		return nil, err
	}
	if err = p.expectKeyword(KeywordTo); err != nil {
		return nil, err
	}
	newTable, err := p.parseTableIdentifier(p.Pos())
	if err != nil {
		return nil, err
	}

	return &TargetPair{
		Old: oldTable,
		New: newTable,
	}, nil
}

func (p *Parser) parseCreateFunction(pos Pos, orReplace bool) (*CreateFunction, error) {
	if err := p.expectKeyword(KeywordFunction); err != nil {
		return nil, err
	}
	ifNotExists, err := p.tryParseIfNotExists()
	if err != nil {
		return nil, err
	}
	functionName, err := p.parseIdent()
	if err != nil {
		return nil, err
	}
	onCluster, err := p.tryParseClusterClause(p.Pos())
	if err != nil {
		return nil, err
	}
	if err := p.expectKeyword(KeywordAs); err != nil {
		return nil, err
	}
	params, err := p.parseFunctionParams(p.Pos())
	if err != nil {
		return nil, err
	}
	if err := p.expectTokenKind(TokenKindArrow); err != nil {
		return nil, err
	}
	expr, err := p.parseExpr(p.Pos())
	if err != nil {
		return nil, err
	}
	return &CreateFunction{
		CreatePos:    pos,
		OrReplace:    orReplace,
		IfNotExists:  ifNotExists,
		FunctionName: functionName,
		OnCluster:    onCluster,
		Params:       params,
		Expr:         expr,
	}, nil
}

// Dictionary parsing functions

func (p *Parser) parseDictionarySchemaClause(pos Pos) (*DictionarySchemaClause, error) {
	if err := p.expectTokenKind(TokenKindLParen); err != nil {
		return nil, err
	}

	schema := &DictionarySchemaClause{
		SchemaPos: pos,
	}

	// Parse first attribute
	attr, err := p.parseDictionaryAttribute(p.Pos())
	if err != nil {
		return nil, err
	}
	schema.Attributes = append(schema.Attributes, attr)

	// Parse additional attributes
	for {
		token, consumeErr := p.tryConsumeTokenKind(TokenKindComma)
		if consumeErr != nil {
			return nil, consumeErr
		}
		if token == nil {
			break
		}
		attr, err := p.parseDictionaryAttribute(p.Pos())
		if err != nil {
			return nil, err
		}
		schema.Attributes = append(schema.Attributes, attr)
	}

	rParenPos := p.Pos()
	if err := p.expectTokenKind(TokenKindRParen); err != nil {
		return nil, err
	}
	schema.RParenPos = rParenPos

	return schema, nil
}

func (p *Parser) parseDictionaryAttribute(pos Pos) (*DictionaryAttribute, error) {
	name, err := p.parseIdent()
	if err != nil {
		return nil, err
	}

	columnType, err := p.parseColumnType(p.Pos())
	if err != nil {
		return nil, err
	}

	attr := &DictionaryAttribute{
		NamePos: pos,
		Name:    name,
		Type:    columnType,
		AttrEnd: columnType.End(),
	}

	// Parse optional attribute properties
	for {
		// end of the property keyword about to be consumed; flag-only
		// properties (HIERARCHICAL, ...) end at the keyword itself
		keywordEnd := p.End()
		switch {
		case p.tryConsumeKeywords(KeywordDefault):
			if attr.Default != nil {
				return nil, fmt.Errorf("duplicate DEFAULT clause")
			}
			literal, err := p.parseLiteral(p.Pos())
			if err != nil {
				return nil, err
			}
			attr.Default = literal
			attr.AttrEnd = literal.End()
		case p.tryConsumeKeywords(KeywordExpression):
			if attr.Expression != nil {
				return nil, fmt.Errorf("duplicate EXPRESSION clause")
			}
			expr, err := p.parseExpr(p.Pos())
			if err != nil {
				return nil, err
			}
			attr.Expression = expr
			attr.AttrEnd = expr.End()
		case p.tryConsumeKeywords(KeywordHierarchical):
			if attr.Hierarchical {
				return nil, fmt.Errorf("duplicate HIERARCHICAL clause")
			}
			attr.Hierarchical = true
			attr.AttrEnd = keywordEnd
		case p.tryConsumeKeywords(KeywordInjective):
			if attr.Injective {
				return nil, fmt.Errorf("duplicate INJECTIVE clause")
			}
			attr.Injective = true
			attr.AttrEnd = keywordEnd
		case p.tryConsumeKeywords(KeywordIs_object_id):
			if attr.IsObjectId {
				return nil, fmt.Errorf("duplicate IS_OBJECT_ID clause")
			}
			attr.IsObjectId = true
			attr.AttrEnd = keywordEnd
		default:
			// No more attribute properties
			return attr, nil
		}
	}
}

func (p *Parser) parseDictionaryEngineClause(pos Pos) (*DictionaryEngineClause, error) {
	engine := &DictionaryEngineClause{
		EnginePos: pos,
	}

	// Parse PRIMARY KEY clause (optional)
	if p.matchKeyword(KeywordPrimary) {
		primaryKey, err := p.parseDictionaryPrimaryKeyClause(p.Pos())
		if err != nil {
			return nil, err
		}
		engine.PrimaryKey = primaryKey
	}

	// Parse engine clauses (SOURCE, LIFETIME, LAYOUT, RANGE, SETTINGS)
	for {
		switch {
		case p.matchKeyword(KeywordSource):
			if engine.Source != nil {
				return nil, fmt.Errorf("duplicate SOURCE clause")
			}
			source, err := p.parseDictionarySourceClause(p.Pos())
			if err != nil {
				return nil, err
			}
			engine.Source = source
		case p.matchKeyword(KeywordLifetime):
			if engine.Lifetime != nil {
				return nil, fmt.Errorf("duplicate LIFETIME clause")
			}
			lifetime, err := p.parseDictionaryLifetimeClause(p.Pos())
			if err != nil {
				return nil, err
			}
			engine.Lifetime = lifetime
		case p.matchKeyword(KeywordLayout):
			if engine.Layout != nil {
				return nil, fmt.Errorf("duplicate LAYOUT clause")
			}
			layout, err := p.parseDictionaryLayoutClause(p.Pos())
			if err != nil {
				return nil, err
			}
			engine.Layout = layout
		case p.matchKeyword(KeywordRange):
			if engine.Range != nil {
				return nil, fmt.Errorf("duplicate RANGE clause")
			}
			rangeClause, err := p.parseDictionaryRangeClause(p.Pos())
			if err != nil {
				return nil, err
			}
			engine.Range = rangeClause
		case p.matchKeyword(KeywordSettings):
			if engine.Settings != nil {
				return nil, fmt.Errorf("duplicate SETTINGS clause")
			}
			settings, err := p.parseDictionarySettingsClause(p.Pos())
			if err != nil {
				return nil, err
			}
			engine.Settings = settings
		default:
			// No more engine clauses
			if engine.Source == nil {
				return nil, fmt.Errorf("SOURCE clause is required for dictionary")
			}
			return engine, nil
		}
	}
}

func (p *Parser) parseDictionaryPrimaryKeyClause(pos Pos) (*DictionaryPrimaryKeyClause, error) {
	if err := p.expectKeyword(KeywordPrimary); err != nil {
		return nil, err
	}
	if err := p.expectKeyword(KeywordKey); err != nil {
		return nil, err
	}

	keys, err := p.parseColumnExprList(p.Pos())
	if err != nil {
		return nil, err
	}

	return &DictionaryPrimaryKeyClause{
		PrimaryKeyPos: pos,
		Keys:          keys,
		RParenPos:     keys.End() - 1,
	}, nil
}

func (p *Parser) parseDictionarySourceClause(pos Pos) (*DictionarySourceClause, error) {
	if err := p.expectKeyword(KeywordSource); err != nil {
		return nil, err
	}

	if err := p.expectTokenKind(TokenKindLParen); err != nil {
		return nil, err
	}

	sourceName, err := p.parseIdent()
	if err != nil {
		return nil, err
	}

	if err := p.expectTokenKind(TokenKindLParen); err != nil {
		return nil, err
	}

	args, err := p.parseDictionaryArgExprs()
	if err != nil {
		return nil, err
	}

	if err := p.expectTokenKind(TokenKindRParen); err != nil {
		return nil, err
	}

	rParenPos := p.Pos()
	if err := p.expectTokenKind(TokenKindRParen); err != nil {
		return nil, err
	}

	return &DictionarySourceClause{
		SourcePos: pos,
		Source:    sourceName,
		Args:      args,
		RParenPos: rParenPos,
	}, nil
}

// parseDictionaryArgExprs parses the arguments of a dictionary clause, which
// are separated by spaces instead of commas. It stops at the closing
// parenthesis and leaves it for the caller to consume.
func (p *Parser) parseDictionaryArgExprs() ([]*DictionaryArgExpr, error) {
	var args []*DictionaryArgExpr
	for !p.matchTokenKind(TokenKindRParen) {
		arg, err := p.parseDictionaryArgExpr(p.Pos())
		if err != nil {
			return nil, err
		}
		args = append(args, arg)
	}
	return args, nil
}

func (p *Parser) parseDictionaryArgExpr(pos Pos) (*DictionaryArgExpr, error) {
	// Argument names come from the source configuration, so they may be any
	// keyword, as in SOURCE(HTTP(URL 'http://host/f.csv' FORMAT 'CSV')).
	name, err := p.parseAnyKeyword()
	if err != nil {
		return nil, err
	}

	// An argument may hold its own list of arguments, as in
	// HEADERS(HEADER(NAME 'API-KEY' VALUE 'key')).
	if p.matchTokenKind(TokenKindLParen) {
		lParenPos := p.Pos()
		_ = p.lexer.consumeToken()

		args, err := p.parseDictionaryArgExprs()
		if err != nil {
			return nil, err
		}

		rParenPos := p.Pos()
		if err := p.expectTokenKind(TokenKindRParen); err != nil {
			return nil, err
		}

		return &DictionaryArgExpr{
			ArgPos:    pos,
			Name:      name,
			Args:      args,
			LParenPos: lParenPos,
			RParenPos: rParenPos,
		}, nil
	}

	var value Expr
	// Parse the value part
	switch {
	case p.matchTokenKind(TokenKindString):
		literal, err := p.parseLiteral(p.Pos())
		if err != nil {
			return nil, err
		}
		value = literal
	case p.matchTokenKind(TokenKindInt), p.matchTokenKind(TokenKindFloat):
		literal, err := p.parseLiteral(p.Pos())
		if err != nil {
			return nil, err
		}
		value = literal
	case p.matchTokenKind(TokenKindIdent):
		ident, err := p.parseIdent()
		if err != nil {
			return nil, err
		}
		// Check if it's followed by optional parentheses
		if p.matchTokenKind(TokenKindLParen) {
			_ = p.lexer.consumeToken() // consume (
			if err := p.expectTokenKind(TokenKindRParen); err != nil {
				return nil, err
			}
			value = &FunctionExpr{
				Name: ident,
			}
		} else {
			value = ident
		}
	default:
		return nil, fmt.Errorf("expected identifier, string or number in dictionary argument, got %s", p.currentTokenKind())
	}

	return &DictionaryArgExpr{
		ArgPos: pos,
		Name:   name,
		Value:  value,
	}, nil
}

func (p *Parser) parseDictionaryLifetimeClause(pos Pos) (*DictionaryLifetimeClause, error) {
	if err := p.expectKeyword(KeywordLifetime); err != nil {
		return nil, err
	}

	if err := p.expectTokenKind(TokenKindLParen); err != nil {
		return nil, err
	}

	lifetime := &DictionaryLifetimeClause{
		LifetimePos: pos,
	}

	// Check for MIN/MAX form
	if p.matchKeyword(KeywordMin) || p.matchKeyword(KeywordMax) {
		isMinFirst := p.matchKeyword(KeywordMin)
		_ = p.lexer.consumeToken() // consume MIN or MAX

		first, err := p.parseNumber(p.Pos())
		if err != nil {
			return nil, err
		}

		// Expect the other keyword
		if isMinFirst {
			if err := p.expectKeyword(KeywordMax); err != nil {
				return nil, err
			}
		} else {
			if err := p.expectKeyword(KeywordMin); err != nil {
				return nil, err
			}
		}

		second, err := p.parseNumber(p.Pos())
		if err != nil {
			return nil, err
		}

		if isMinFirst {
			lifetime.Min = first
			lifetime.Max = second
		} else {
			lifetime.Min = second
			lifetime.Max = first
		}
	} else {
		// Simple form: LIFETIME(value)
		value, err := p.parseNumber(p.Pos())
		if err != nil {
			return nil, err
		}
		lifetime.Value = value
	}

	rParenPos := p.Pos()
	if err := p.expectTokenKind(TokenKindRParen); err != nil {
		return nil, err
	}
	lifetime.RParenPos = rParenPos

	return lifetime, nil
}

func (p *Parser) parseDictionaryLayoutClause(pos Pos) (*DictionaryLayoutClause, error) {
	if err := p.expectKeyword(KeywordLayout); err != nil {
		return nil, err
	}

	if err := p.expectTokenKind(TokenKindLParen); err != nil {
		return nil, err
	}

	layoutName, err := p.parseIdent()
	if err != nil {
		return nil, err
	}

	if err := p.expectTokenKind(TokenKindLParen); err != nil {
		return nil, err
	}

	args, err := p.parseDictionaryArgExprs()
	if err != nil {
		return nil, err
	}

	if err := p.expectTokenKind(TokenKindRParen); err != nil {
		return nil, err
	}

	rParenPos := p.Pos()
	if err := p.expectTokenKind(TokenKindRParen); err != nil {
		return nil, err
	}

	return &DictionaryLayoutClause{
		LayoutPos: pos,
		Layout:    layoutName,
		Args:      args,
		RParenPos: rParenPos,
	}, nil
}

func (p *Parser) parseDictionaryRangeClause(pos Pos) (*DictionaryRangeClause, error) {
	if err := p.expectKeyword(KeywordRange); err != nil {
		return nil, err
	}

	if err := p.expectTokenKind(TokenKindLParen); err != nil {
		return nil, err
	}

	rangeClause := &DictionaryRangeClause{
		RangePos: pos,
	}

	// Parse MIN identifier MAX identifier or MAX identifier MIN identifier
	if p.matchKeyword(KeywordMin) {
		if err := p.expectKeyword(KeywordMin); err != nil {
			return nil, err
		}
		min, err := p.parseIdent()
		if err != nil {
			return nil, err
		}
		if err := p.expectKeyword(KeywordMax); err != nil {
			return nil, err
		}
		max, err := p.parseIdent()
		if err != nil {
			return nil, err
		}
		rangeClause.Min = min
		rangeClause.Max = max
	} else if p.matchKeyword(KeywordMax) {
		if err := p.expectKeyword(KeywordMax); err != nil {
			return nil, err
		}
		max, err := p.parseIdent()
		if err != nil {
			return nil, err
		}
		if err := p.expectKeyword(KeywordMin); err != nil {
			return nil, err
		}
		min, err := p.parseIdent()
		if err != nil {
			return nil, err
		}
		rangeClause.Min = min
		rangeClause.Max = max
	} else {
		return nil, fmt.Errorf("expected MIN or MAX in RANGE clause")
	}

	rParenPos := p.Pos()
	if err := p.expectTokenKind(TokenKindRParen); err != nil {
		return nil, err
	}
	rangeClause.RParenPos = rParenPos

	return rangeClause, nil
}

func (p *Parser) parseDictionarySettingsClause(pos Pos) (*SettingsClause, error) {
	if err := p.expectKeyword(KeywordSettings); err != nil {
		return nil, err
	}

	if err := p.expectTokenKind(TokenKindLParen); err != nil {
		return nil, err
	}

	settings := &SettingsClause{SettingsPos: pos, ListEnd: pos}
	items := make([]*SettingExpr, 0)
	// Parse first setting
	expr, err := p.parseSettingsExpr(p.Pos())
	if err != nil {
		return nil, err
	}
	items = append(items, expr)

	// Parse additional settings
	for {
		token, consumeErr := p.tryConsumeTokenKind(TokenKindComma)
		if consumeErr != nil {
			return nil, consumeErr
		}
		if token == nil {
			break
		}
		expr, err := p.parseSettingsExpr(p.Pos())
		if err != nil {
			return nil, err
		}
		items = append(items, expr)
	}

	if len(items) > 0 {
		settings.ListEnd = items[len(items)-1].End()
	}
	settings.Items = items

	if err := p.expectTokenKind(TokenKindRParen); err != nil {
		return nil, err
	}

	return settings, nil
}
