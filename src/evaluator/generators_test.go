package evaluator

import (
	"BanglaCode/src/ast"
	"BanglaCode/src/object"
	"testing"
)

func TestGeneratorResumesNestedBranchWithinWhileLoop(t *testing.T) {
	index := generatorIdentifier("i")
	condition := generatorBinary(
		generatorBinary(generatorIdentifier("i"), "%", generatorNumber(2)),
		"==",
		generatorNumber(0),
	)
	body := &ast.BlockStatement{Statements: []ast.Statement{
		&ast.IfStatement{
			Condition: condition,
			Consequence: &ast.BlockStatement{Statements: []ast.Statement{
				generatorYield(generatorIdentifier("i")),
			}},
			Alternative: &ast.BlockStatement{Statements: []ast.Statement{
				generatorYield(generatorBinary(generatorIdentifier("i"), "+", generatorNumber(10))),
			}},
		},
		generatorExpression(generatorAssign("i", generatorBinary(generatorIdentifier("i"), "+", generatorNumber(1)))),
	}}
	generator := newTestGenerator(&ast.BlockStatement{Statements: []ast.Statement{
		&ast.VariableDeclaration{Name: index, Value: generatorNumber(0)},
		&ast.WhileStatement{
			Condition: generatorBinary(generatorIdentifier("i"), "<", generatorNumber(4)),
			Body:      body,
		},
	}})

	for _, expected := range []float64{0, 11, 2, 13} {
		assertGeneratorNext(t, generatorNext(generator), expected, false)
	}
	assertGeneratorNext(t, generatorNext(generator), 0, true)
}

func TestGeneratorForLoopUpdateRunsAfterYield(t *testing.T) {
	generator := newTestGenerator(&ast.BlockStatement{Statements: []ast.Statement{
		&ast.ForStatement{
			Init: &ast.VariableDeclaration{Name: generatorIdentifier("i"), Value: generatorNumber(0)},
			Condition: generatorBinary(
				generatorIdentifier("i"),
				"<",
				generatorNumber(3),
			),
			Update: generatorAssign("i", generatorBinary(generatorIdentifier("i"), "+", generatorNumber(1))),
			Body: &ast.BlockStatement{Statements: []ast.Statement{
				generatorYield(generatorIdentifier("i")),
			}},
		},
	}})

	for expected := float64(0); expected < 3; expected++ {
		assertGeneratorNext(t, generatorNext(generator), expected, false)
	}
	assertGeneratorNext(t, generatorNext(generator), 0, true)
}

func newTestGenerator(body *ast.BlockStatement) *object.Generator {
	env := object.NewEnvironment()
	return &object.Generator{
		Function: &object.Function{Body: body, Env: env, IsGenerator: true},
		Env:      env,
	}
}

func assertGeneratorNext(t *testing.T, result *object.Map, expected float64, done bool) {
	t.Helper()
	doneValue, ok := result.Pairs["done"].(*object.Boolean)
	if !ok || doneValue.Value != done {
		t.Fatalf("expected done=%t, got %v", done, result.Pairs["done"])
	}
	if done {
		if result.Pairs["value"] != object.NULL {
			t.Fatalf("expected completed generator value to be null, got %v", result.Pairs["value"])
		}
		return
	}
	value, ok := result.Pairs["value"].(*object.Number)
	if !ok || value.Value != expected {
		t.Fatalf("expected value %v, got %v", expected, result.Pairs["value"])
	}
}

func generatorNumber(value float64) *ast.NumberLiteral {
	return &ast.NumberLiteral{Value: value}
}

func generatorIdentifier(value string) *ast.Identifier {
	return &ast.Identifier{Value: value}
}

func generatorBinary(left ast.Expression, operator string, right ast.Expression) *ast.BinaryExpression {
	return &ast.BinaryExpression{Left: left, Operator: operator, Right: right}
}

func generatorYield(value ast.Expression) *ast.ExpressionStatement {
	return &ast.ExpressionStatement{Expression: &ast.YieldExpression{Expression: value}}
}

func generatorExpression(value ast.Expression) *ast.ExpressionStatement {
	return &ast.ExpressionStatement{Expression: value}
}

func generatorAssign(name string, value ast.Expression) *ast.AssignmentExpression {
	return &ast.AssignmentExpression{
		Name:     generatorIdentifier(name),
		Operator: "=",
		Value:    value,
	}
}
