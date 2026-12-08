package parser

import (
	"fmt"
	"strings"
)

// systemShape is what follows the words of a SYSTEM command.
type systemShape struct {
	cluster bool // ON CLUSTER c, written before the target
	target  systemTarget
}

type systemTarget int

const (
	noTarget      systemTarget = iota
	optionalTable              // [db.]table, which may be left out
	requiredTable              // [db.]table
	requiredName               // a name without a database
)

var (
	systemNoArgs         = systemShape{}
	systemOnCluster      = systemShape{cluster: true}
	systemOnView         = systemShape{target: requiredTable}
	systemOnName         = systemShape{target: requiredName}
	systemOnClusterTable = systemShape{cluster: true, target: requiredTable}
	systemOnClusterName  = systemShape{cluster: true, target: requiredName}
	systemOnClusterMaybe = systemShape{cluster: true, target: optionalTable}
)

// systemCommands lists the SYSTEM commands that have no arguments of their own, by what they take after their words.
// Every command that starts with CLEAR also has a DROP form, as in SYSTEM DROP MARK CACHE.
var systemCommands = []struct {
	shape    systemShape
	commands []string
}{
	{systemNoArgs, []string{
		"CANCEL ALL BACKGROUND", "CLEAR FORMAT SCHEMA CACHE", "CLEAR SCHEMA CACHE", "FREE MEMORY",
		"PAUSE ALL BACKGROUND", "PAUSE VIEWS", "REFRESH ALL BACKGROUND", "START ALL BACKGROUND", "START VIEWS",
		"STOP ALL BACKGROUND", "STOP VIEWS",
	}},
	{systemOnCluster, []string{
		"CLEAR AVRO SCHEMA CACHE", "CLEAR COMPILED EXPRESSION CACHE", "CLEAR CONNECTIONS CACHE",
		"CLEAR DISTRIBUTED CACHE", "CLEAR DNS CACHE", "CLEAR ENCRYPTION HEADERS CACHE", "CLEAR FILESYSTEM CACHE",
		"CLEAR ICEBERG METADATA CACHE", "CLEAR INDEX MARK CACHE", "CLEAR INDEX UNCOMPRESSED CACHE", "CLEAR MARK CACHE",
		"CLEAR MMAP CACHE", "CLEAR PAGE CACHE", "CLEAR PAIMON METADATA CACHE", "CLEAR PARQUET METADATA CACHE",
		"CLEAR POINT IN POLYGON CACHE", "CLEAR PRIMARY INDEX CACHE", "CLEAR QUERY CACHE", "CLEAR QUERY CONDITION CACHE",
		"CLEAR S3 CLIENT CACHE", "CLEAR TEXT INDEX CACHES", "CLEAR TEXT INDEX HEADER CACHE",
		"CLEAR TEXT INDEX POSTINGS CACHE", "CLEAR TEXT INDEX TOKENS CACHE", "CLEAR UNCOMPRESSED CACHE",
		"CLEAR VECTOR SIMILARITY INDEX CACHE", "JEMALLOC DISABLE PROFILE", "JEMALLOC ENABLE PROFILE",
		"JEMALLOC FLUSH PROFILE", "JEMALLOC PURGE", "RECONNECT ZOOKEEPER", "RELOAD ASYNCHRONOUS METRICS", "RELOAD CONFIG",
		"RELOAD FUNCTIONS", "RELOAD USERS", "REPLICA READY", "REPLICA UNREADY", "RESET COVERAGE", "RESET DDL WORKER",
		"RESTART REPLICAS", "SHUTDOWN", "START REPLICATED DDL QUERIES", "START THREAD FUZZER", "STOP REPLICATED DDL QUERIES",
		"STOP THREAD FUZZER", "SYNC FILE CACHE", "SYNC FILESYSTEM CACHE", "SYNC TRANSACTION LOG", "UNLOAD DICTIONARIES",
	}},
	{systemOnView, []string{
		"CANCEL VIEW", "PAUSE VIEW", "REFRESH VIEW", "START REPLICATED VIEW", "START VIEW", "STOP REPLICATED VIEW", "STOP VIEW",
		"WAIT VIEW",
	}},
	{systemOnName, []string{
		"DISABLE FAILPOINT", "ENABLE FAILPOINT", "NOTIFY FAILPOINT", "RELOAD DELTA KERNEL TRACING", "WAIT FAILPOINT",
	}},
	{systemOnClusterTable, []string{
		"FLUSH DISTRIBUTED", "PREWARM MARK CACHE", "PREWARM PRIMARY INDEX CACHE",
		"RESTART REPLICA", "RESTORE REPLICA", "SYNC REPLICA", "UNLOAD DICTIONARY", "WAIT LOADING PARTS", "WAIT QUERY RUNNER",
	}},
	{systemOnClusterName, []string{
		"CLEAR DISK METADATA CACHE", "RELOAD FUNCTION", "RESTART DISK", "RESTORE DATABASE REPLICA", "SYNC DATABASE REPLICA",
		"WAIT BLOBS CLEANUP",
	}},
	{systemOnClusterMaybe, []string{
		"FLUSH ASYNC INSERT QUEUE", "FLUSH LOGS", "LOAD PRIMARY KEY", "START CLEANUP", "START DISTRIBUTED SENDS",
		"START FETCHES", "START MERGES", "START MOVES", "START PULLING REPLICATION LOG", "START REDUCE BLOCKING PARTS",
		"START REPLICATED SENDS", "START REPLICATION QUEUES", "START TTL MERGES", "START VIRTUAL PARTS UPDATE",
		"STOP CLEANUP", "STOP DISTRIBUTED SENDS", "STOP FETCHES", "STOP MERGES", "STOP MOVES", "STOP PULLING REPLICATION LOG",
		"STOP REDUCE BLOCKING PARTS", "STOP REPLICATED SENDS", "STOP REPLICATION QUEUES", "STOP TTL MERGES",
		"STOP VIRTUAL PARTS UPDATE", "SYNC MERGES", "UNLOAD PRIMARY KEY",
	}},
}

// tryConsumeWords consumes the words, which may be keywords or plain identifiers, or none of them. It returns where
// the last word ends.
func (p *Parser) tryConsumeWords(words []string) (Pos, bool) {
	savedState := p.lexer.saveState()
	var end Pos
	for _, word := range words {
		if !p.matchTokenKind(TokenKindKeyword, TokenKindIdent) || !strings.EqualFold(p.current().String, word) {
			p.lexer.restoreState(savedState)
			return 0, false
		}
		end = p.End()
		_ = p.lexer.consumeToken()
	}
	return end, true
}

func (p *Parser) parseSystemCommandExpr(pos Pos) (*SystemCommandExpr, error) {
	shape, command, end, found := p.consumeSystemCommand()
	if !found {
		return nil, fmt.Errorf("expected a SYSTEM command, got %q", p.currentTokenString())
	}
	expr := &SystemCommandExpr{CommandPos: pos, StatementEnd: end, Command: command}

	var err error
	if shape.cluster {
		if expr.OnCluster, err = p.tryParseClusterClause(p.Pos()); err != nil {
			return nil, err
		}
		if expr.OnCluster != nil {
			expr.StatementEnd = expr.OnCluster.End()
		}
	}
	switch {
	case shape.target == requiredName:
		name, err := p.parseIdent()
		if err != nil {
			return nil, err
		}
		expr.Target = &TableIdentifier{Table: name}
	case shape.target == requiredTable, shape.target == optionalTable && p.matchTokenKind(TokenKindIdent):
		if expr.Target, err = p.parseTableIdentifier(p.Pos()); err != nil {
			return nil, err
		}
	}
	if expr.Target != nil {
		expr.StatementEnd = expr.Target.End()
	}
	return expr, nil
}

// consumeSystemCommand consumes the words of a command in systemCommands, and returns what the command takes after them
// and where its words end.
func (p *Parser) consumeSystemCommand() (shape systemShape, command string, end Pos, found bool) {
	for _, group := range systemCommands {
		for _, name := range group.commands {
			words := strings.Fields(name)
			if end, ok := p.tryConsumeWords(words); ok {
				return group.shape, name, end, true
			}
			if words[0] == KeywordClear {
				words[0] = KeywordDrop
				if end, ok := p.tryConsumeWords(words); ok {
					return group.shape, strings.Join(words, " "), end, true
				}
			}
		}
	}
	return systemShape{}, "", 0, false
}
