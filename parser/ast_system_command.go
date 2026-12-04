package parser

// SystemCommandExpr is SYSTEM command [ON CLUSTER c] [target], for the commands that take nothing else. Command is the
// words of the command in upper case as written (STOP MERGES, or DROP MARK CACHE for its alias CLEAR MARK CACHE), and
// Target is the table, view or name the command applies to. A name, such as a fail point or a database, is a
// TableIdentifier with only Table set.
type SystemCommandExpr struct {
	CommandPos   Pos
	StatementEnd Pos
	Command      string
	OnCluster    *ClusterClause
	Target       *TableIdentifier
}

func (s *SystemCommandExpr) Pos() Pos {
	return s.CommandPos
}

func (s *SystemCommandExpr) End() Pos {
	return s.StatementEnd
}

func (s *SystemCommandExpr) Accept(visitor ASTVisitor) error {
	visitor.Enter(s)
	defer visitor.Leave(s)
	if s.OnCluster != nil {
		if err := s.OnCluster.Accept(visitor); err != nil {
			return err
		}
	}
	if s.Target != nil {
		if err := s.Target.Accept(visitor); err != nil {
			return err
		}
	}
	return visitor.VisitSystemCommandExpr(s)
}
