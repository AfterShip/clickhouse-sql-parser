package parser

import "fmt"

func (p *Parser) parseDropDatabase(pos Pos, isDetach bool) (*DropDatabase, error) {
	if err := p.expectKeyword(KeywordDatabase); err != nil {
		return nil, err
	}

	isExists, err := p.tryParseIfExists()
	if err != nil {
		return nil, err
	}

	name, err := p.parseIdent()
	if err != nil {
		return nil, err
	}

	statementEnd := name.End()

	onCluster, err := p.tryParseClusterClause(p.Pos())
	if err != nil {
		return nil, err
	}
	if onCluster != nil {
		statementEnd = onCluster.End()
	}

	permanently, permanentlyEnd := p.tryParsePermanently(isDetach)
	if permanently {
		statementEnd = permanentlyEnd
	}

	modifier, err := p.tryParseModifier()
	if err != nil {
		return nil, err
	}
	if modifier != "" {
		statementEnd = p.Pos()
	}

	return &DropDatabase{
		DropPos:      pos,
		Name:         name,
		IfExists:     isExists,
		OnCluster:    onCluster,
		Modifier:     modifier,
		IsDetach:     isDetach,
		Permanently:  permanently,
		StatementEnd: statementEnd,
	}, nil
}

func (p *Parser) parseDropObject(pos Pos) (*DropObject, error) {
	var target string
	switch {
	case p.tryConsumeKeywords(KeywordNamed, KeywordCollection):
		target = KeywordNamed + " " + KeywordCollection
	case p.tryConsumeKeywords(KeywordFunction):
		target = KeywordFunction
	case p.tryConsumeKeywords(KeywordWorkload):
		target = KeywordWorkload
	case p.tryConsumeKeywords(KeywordResource):
		target = KeywordResource
	default:
		return nil, fmt.Errorf("expected NAMED COLLECTION, FUNCTION, WORKLOAD or RESOURCE, got %s", p.currentTokenString())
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

	onCluster, err := p.tryParseClusterClause(p.Pos())
	if err != nil {
		return nil, err
	}
	if onCluster != nil {
		statementEnd = onCluster.End()
	}

	return &DropObject{
		DropPos:      pos,
		StatementEnd: statementEnd,
		Target:       target,
		IfExists:     ifExists,
		Name:         name,
		OnCluster:    onCluster,
	}, nil
}

func (p *Parser) parseDropStmt(pos Pos, isDetach bool) (*DropStmt, error) {
	var isTemporary bool
	dropTarget := KeywordTable
	switch {
	case p.tryConsumeKeywords(KeywordDictionary):
		dropTarget = KeywordDictionary
	case p.tryConsumeKeywords(KeywordView):
		dropTarget = KeywordView
	default:
		isTemporary = p.tryConsumeKeywords(KeywordTemporary)
		if isTemporary && isDetach {
			return nil, fmt.Errorf("DETACH TEMPORARY TABLE is not supported")
		}
		if err := p.expectKeyword(KeywordTable); err != nil {
			return nil, err
		}
	}

	isExists, err := p.tryParseIfExists()
	if err != nil {
		return nil, err
	}

	name, err := p.parseTableIdentifier(p.Pos())
	if err != nil {
		return nil, err
	}

	onCluster, err := p.tryParseClusterClause(p.Pos())
	if err != nil {
		return nil, err
	}

	permanently, _ := p.tryParsePermanently(isDetach)

	modifier, err := p.tryParseModifier()
	if err != nil {
		return nil, err
	}

	return &DropStmt{
		DropPos:      pos,
		DropTarget:   dropTarget,
		Name:         name,
		IfExists:     isExists,
		OnCluster:    onCluster,
		IsTemporary:  isTemporary,
		Modifier:     modifier,
		IsDetach:     isDetach,
		Permanently:  permanently,
		StatementEnd: p.Pos(),
	}, nil
}

// tryParsePermanently consumes the PERMANENTLY of a DETACH, and returns where it ends.
func (p *Parser) tryParsePermanently(isDetach bool) (bool, Pos) {
	if !isDetach || !p.matchKeyword(KeywordPermanently) {
		return false, 0
	}
	end := p.End()
	_ = p.lexer.consumeToken()
	return true, end
}

func (p *Parser) tryParseModifier() (string, error) {
	switch {
	case p.tryConsumeKeywords(KeywordSync):
		return "SYNC", nil
	case p.tryConsumeKeywords(KeywordNo):
		if err := p.expectKeyword(KeywordDelay); err != nil {
			return "", err
		}
		return "NO DELAY", nil
	}
	return "", nil
}
