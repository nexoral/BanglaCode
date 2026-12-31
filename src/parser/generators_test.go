package parser

import (
	"BanglaCode/src/ast"
	"BanglaCode/src/lexer"
	"strings"
	"testing"
)

func TestGeneratorRejectsUnsupportedYieldPlacements(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "variable initializer",
			input: `kaj g() { dhoro value = utpadan 1; }`,
		},
		{
			name:  "for-loop initializer",
			input: `kaj g() { ghuriye (utpadan 1; sotti; i = i + 1) {} }`,
		},
		{
			name:  "call argument",
			input: `kaj g() { f(utpadan 1); utpadan 2; }`,
		},
		{
			name:  "binary operand",
			input: `kaj g() { dhoro value = 1 + utpadan 2; }`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := New(lexer.New(tt.input))
			p.ParseProgram()
			if len(p.Errors()) == 0 {
				t.Fatal("expected an unsupported-yield parser error")
			}
			if !strings.Contains(p.Errors()[0], "must be a standalone expression statement") {
				t.Fatalf("expected a clear yield placement error, got %q", p.Errors()[0])
			}
		})
	}
}

func TestGeneratorAllowsStandaloneYieldInNestedControlFlow(t *testing.T) {
	input := `
		kaj g() {
			jodi (sotti) {
				utpadan 1 + 2;
			} nahole {
				jotokkhon (mittha) {
					utpadan 3;
				}
			}
		}
	`
	p := New(lexer.New(input))
	program := p.ParseProgram()
	if len(p.Errors()) != 0 {
		t.Fatalf("unexpected parser errors: %v", p.Errors())
	}

	stmt, ok := program.Statements[0].(*ast.ExpressionStatement)
	if !ok {
		t.Fatalf("expected function expression statement, got %T", program.Statements[0])
	}
	fn, ok := stmt.Expression.(*ast.FunctionLiteral)
	if !ok {
		t.Fatalf("expected function literal, got %T", stmt.Expression)
	}
	if !fn.IsGenerator {
		t.Fatal("yield in nested if/loop bodies should mark the function as a generator")
	}
}
