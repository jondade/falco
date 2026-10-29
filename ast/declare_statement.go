package ast

import (
	"bytes"
)

// Scope keywords which are accepted on the declare statement.
const (
	// LocalScope variables live until the end of the subroutine they are declared in
	LocalScope = "local"
	// BlockScope variables live until the end of the nearest enclosing braces
	BlockScope = "block"
)

type DeclareStatement struct {
	*Meta
	Name      *Ident
	ValueType *Ident
	Value     Expression
	// Scope is the declaration scope keyword, either "local" or "block".
	// An empty value is treated as "local" for backwards compatibility.
	Scope string
}

// ScopeKeyword returns the scope keyword to render, defaulting to "local".
func (d *DeclareStatement) ScopeKeyword() string {
	if d.Scope == "" {
		return LocalScope
	}
	return d.Scope
}

// IsBlockScoped returns true when the variable is declared with "declare block".
func (d *DeclareStatement) IsBlockScoped() bool {
	return d.Scope == BlockScope
}

func (d *DeclareStatement) ID() uint64     { return d.Meta.ID }
func (d *DeclareStatement) Statement()     {}
func (d *DeclareStatement) GetMeta() *Meta { return d.Meta }
func (d *DeclareStatement) String() string {
	var buf bytes.Buffer

	buf.WriteString(d.LeadingComment(lineFeed))
	buf.WriteString(indent(d.Nest))
	buf.WriteString("declare")
	buf.WriteString(paddingLeft(d.InfixComment(inline)))
	buf.WriteString(" " + d.ScopeKeyword())
	buf.WriteString(padding(d.Name.String()))
	buf.WriteString(d.ValueType.String())
	if d.Value != nil {
		buf.WriteString(" = ")
		buf.WriteString(d.Value.String())
	}
	buf.WriteString(";")
	buf.WriteString(d.TrailingComment(inline))
	buf.WriteString("\n")

	return buf.String()
}
