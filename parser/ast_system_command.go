package parser

// SystemCommandExpr is SYSTEM command [ON CLUSTER c] [target], for the commands that take nothing else. Command is the
// words of the command in upper case as written (STOP MERGES, or DROP MARK CACHE for its alias CLEAR MARK CACHE).
// Target is the table or view the command applies to, and Name is the name it applies to when that is not a table, such
// as a fail point or a database.
type SystemCommandExpr struct {
	CommandPos   Pos
	StatementEnd Pos
	Command      string
	OnCluster    *ClusterClause
	Target       *TableIdentifier
	Name         *Ident `json:",omitempty"`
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
	if s.Name != nil {
		if err := s.Name.Accept(visitor); err != nil {
			return err
		}
	}
	return visitor.VisitSystemCommandExpr(s)
}
