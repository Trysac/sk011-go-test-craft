package lib

// Add returns a+b.
func Add(a, b int) int { return a + b }

// Sub returns a-b.
func Sub(a, b int) int { return a - b }

// ParseList splits a comma list.
func ParseList(s string) []string { return nil }

type parser struct{}

// Next is a method on an unexported type.
func (p *parser) Next() {}
