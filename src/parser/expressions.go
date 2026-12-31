package parser

import (
	"BanglaCode/src/ast"
	"BanglaCode/src/lexer"
	"fmt"
	"strconv"
)

// parseExpression parses expressions with precedence climbing
func (p *Parser) parseExpression(precedence int) ast.Expression {
	prefix := p.prefixParseFns[p.curToken.Type]
	if prefix == nil {
		p.noPrefixParseFnError(p.curToken.Type)
		return nil
	}
	leftExp := prefix()

	for !p.peekTokenIs(lexer.SEMICOLON) && precedence < p.peekPrecedence() {
		infix := p.infixParseFns[p.peekToken.Type]
		if infix == nil {
			return leftExp
		}

		p.nextToken()

		leftExp = infix(leftExp)
	}

	return leftExp
}

// noPrefixParseFnError reports an error for missing prefix parse function
func (p *Parser) noPrefixParseFnError(t lexer.TokenType) {
	msg := fmt.Sprintf("no prefix parse function for %s found at line %d, column %d",
		t, p.curToken.Line, p.curToken.Column)
	p.errors = append(p.errors, msg)
}

// ==================== Prefix Expressions ====================

// parseIdentifier parses an identifier
func (p *Parser) parseIdentifier() ast.Expression {
	return &ast.Identifier{Token: p.curToken, Value: p.curToken.Literal}
}

// parseNumberLiteral parses a number literal
func (p *Parser) parseNumberLiteral() ast.Expression {
	lit := &ast.NumberLiteral{Token: p.curToken}

	value, err := strconv.ParseFloat(p.curToken.Literal, 64)
	if err != nil {
		msg := fmt.Sprintf("could not parse %q as number", p.curToken.Literal)
		p.errors = append(p.errors, msg)
		return nil
	}

	lit.Value = value
	return lit
}

// parseStringLiteral parses a string literal
func (p *Parser) parseStringLiteral() ast.Expression {
	return &ast.StringLiteral{Token: p.curToken, Value: p.curToken.Literal}
}

// parseTemplateLiteral parses a template literal with ${expression} interpolation
func (p *Parser) parseTemplateLiteral() ast.Expression {
	return &ast.TemplateLiteral{Token: p.curToken, Value: p.curToken.Literal}
}

// parseBooleanLiteral parses sotti/mittha
func (p *Parser) parseBooleanLiteral() ast.Expression {
	return &ast.BooleanLiteral{Token: p.curToken, Value: p.curTokenIs(lexer.SOTTI)}
}

// parseNullLiteral parses khali
func (p *Parser) parseNullLiteral() ast.Expression {
	return &ast.NullLiteral{Token: p.curToken}
}

// parseUnaryExpression parses -x, !x, na x
func (p *Parser) parseUnaryExpression() ast.Expression {
	expression := &ast.UnaryExpression{
		Token:    p.curToken,
		Operator: p.curToken.Literal,
	}

	p.nextToken()

	expression.Right = p.parseExpression(PREFIX)

	return expression
}

// parseGroupedExpression parses (expression)
func (p *Parser) parseGroupedExpression() ast.Expression {
	if p.peekTokenIs(lexer.RPAREN) {
		return p.parseEmptyArrowParams()
	}
	p.nextToken()
	first := p.parseExpression(LOWEST)
	if first == nil {
		return nil
	}
	if ident, ok := first.(*ast.Identifier); ok {
		return p.parseGroupedIdentifierOrArrow(first, ident)
	}
	if !p.expectPeek(lexer.RPAREN) {
		return nil
	}
	return first
}

func (p *Parser) parseEmptyArrowParams() ast.Expression {
	lp := p.curToken
	p.nextToken()
	if p.peekTokenIs(lexer.ARROW) {
		return &ast.ArrowParamList{Token: lp, Params: []*ast.Identifier{}}
	}
	return nil
}

func (p *Parser) parseGroupedIdentifierOrArrow(first ast.Expression, ident *ast.Identifier) ast.Expression {
	params := []*ast.Identifier{ident}
	for p.peekTokenIs(lexer.COMMA) {
		p.nextToken()
		if !p.expectPeek(lexer.IDENT) {
			return nil
		}
		params = append(params, &ast.Identifier{Token: p.curToken, Value: p.curToken.Literal})
	}
	if !p.expectPeek(lexer.RPAREN) {
		return nil
	}
	if p.peekTokenIs(lexer.ARROW) {
		return &ast.ArrowParamList{Token: p.curToken, Params: params}
	}
	if len(params) == 1 {
		return first
	}
	p.errors = append(p.errors, "grouped identifier list is only valid for arrow functions")
	return nil
}

// parseArrayLiteral parses [elements]
func (p *Parser) parseArrayLiteral() ast.Expression {
	array := &ast.ArrayLiteral{Token: p.curToken}
	array.Elements = p.parseExpressionList(lexer.RBRACKET)
	return array
}

// parseMapLiteral parses {key: value}
func (p *Parser) parseMapLiteral() ast.Expression {
	mapLit := &ast.MapLiteral{Token: p.curToken}
	mapLit.Pairs = make(map[ast.Expression]ast.Expression)

	for !p.peekTokenIs(lexer.RBRACE) {
		p.nextToken()
		key := p.parseExpression(LOWEST)

		if !p.expectPeek(lexer.COLON) {
			return nil
		}

		p.nextToken()
		value := p.parseExpression(LOWEST)

		mapLit.Pairs[key] = value

		if !p.peekTokenIs(lexer.RBRACE) && !p.expectPeek(lexer.COMMA) {
			return nil
		}
	}

	if !p.expectPeek(lexer.RBRACE) {
		return nil
	}

	return mapLit
}

// parseFunctionLiteral parses kaj name(params) { body }
func (p *Parser) parseFunctionLiteral() ast.Expression {
	lit := &ast.FunctionLiteral{Token: p.curToken}

	// Optional generator marker: kaj* (...)
	if p.peekTokenIs(lexer.ASTERISK) {
		p.nextToken()
		lit.IsGenerator = true
	}

	// Check if function has a name
	if p.peekTokenIs(lexer.IDENT) {
		p.nextToken()
		lit.Name = &ast.Identifier{Token: p.curToken, Value: p.curToken.Literal}
	}

	if !p.expectPeek(lexer.LPAREN) {
		return nil
	}

	params, restParam := p.parseFunctionParametersWithRest()
	lit.Parameters = params
	lit.RestParameter = restParam

	if !p.expectPeek(lexer.LBRACE) {
		return nil
	}

	lit.Body = p.parseBlockStatement()

	// Check if this is a generator function by scanning for yield
	lit.IsGenerator = lit.IsGenerator || p.containsYield(lit.Body)
	p.validateGeneratorYieldPlacements(lit.Body)

	return lit
}

// parseAsyncFunctionLiteral parses proyash kaj name(params) { body }
func (p *Parser) parseAsyncFunctionLiteral() ast.Expression {
	token := p.curToken // PROYASH token

	// Must be followed by 'kaj'
	if !p.expectPeek(lexer.KAJ) {
		return nil
	}

	lit := &ast.AsyncFunctionLiteral{Token: token}

	// Check if function has a name
	if p.peekTokenIs(lexer.IDENT) {
		p.nextToken()
		lit.Name = &ast.Identifier{Token: p.curToken, Value: p.curToken.Literal}
	}

	if !p.expectPeek(lexer.LPAREN) {
		return nil
	}

	params, restParam := p.parseFunctionParametersWithRest()
	lit.Parameters = params
	lit.RestParameter = restParam

	if !p.expectPeek(lexer.LBRACE) {
		return nil
	}

	lit.Body = p.parseBlockStatement()

	return lit
}

// parseAwaitExpression parses opekha expression
func (p *Parser) parseAwaitExpression() ast.Expression {
	exp := &ast.AwaitExpression{Token: p.curToken}

	p.nextToken()
	exp.Expression = p.parseExpression(PREFIX)

	return exp
}

// parseYieldExpression parses utpadan expression (generator yield)
func (p *Parser) parseYieldExpression() ast.Expression {
	exp := &ast.YieldExpression{Token: p.curToken}

	// yield can be used alone or with a value
	if !p.peekTokenIs(lexer.SEMICOLON) && !p.peekTokenIs(lexer.RBRACE) {
		p.nextToken()
		exp.Expression = p.parseExpression(LOWEST)
	}

	return exp
}

// parseFunctionParameters parses function parameter list (legacy, kept for compatibility)
func (p *Parser) parseFunctionParameters() []*ast.Identifier {
	params, _ := p.parseFunctionParametersWithRest()
	return params
}

// parseFunctionParametersWithRest parses function parameters including rest parameter
func (p *Parser) parseFunctionParametersWithRest() ([]*ast.Identifier, *ast.Identifier) {
	identifiers := []*ast.Identifier{}

	if p.peekTokenIs(lexer.RPAREN) {
		p.nextToken()
		return identifiers, nil
	}
	p.nextToken()
	if p.curTokenIs(lexer.DOTDOTDOT) {
		return p.parseRestOnlyParameters(identifiers)
	}
	ident := &ast.Identifier{Token: p.curToken, Value: p.curToken.Literal}
	identifiers = append(identifiers, ident)
	for p.peekTokenIs(lexer.COMMA) {
		p.nextToken()
		p.nextToken()
		if p.curTokenIs(lexer.DOTDOTDOT) {
			return p.parseRestOnlyParameters(identifiers)
		}
		ident := &ast.Identifier{Token: p.curToken, Value: p.curToken.Literal}
		identifiers = append(identifiers, ident)
	}
	if !p.expectPeek(lexer.RPAREN) {
		return nil, nil
	}
	return identifiers, nil
}

func (p *Parser) parseRestOnlyParameters(identifiers []*ast.Identifier) ([]*ast.Identifier, *ast.Identifier) {
	if !p.expectPeek(lexer.IDENT) {
		return nil, nil
	}
	restParam := &ast.Identifier{Token: p.curToken, Value: p.curToken.Literal}
	if !p.expectPeek(lexer.RPAREN) {
		return nil, nil
	}
	return identifiers, restParam
}

// parseNewExpression parses notun ClassName(args)
func (p *Parser) parseNewExpression() ast.Expression {
	exp := &ast.NewExpression{Token: p.curToken}

	p.nextToken()
	exp.Class = p.parseExpression(CALL)

	if p.peekTokenIs(lexer.LPAREN) {
		p.nextToken()
		exp.Arguments = p.parseExpressionList(lexer.RPAREN)
	}

	return exp
}

// ==================== Infix Expressions ====================

// parseBinaryExpression parses binary operators (+, -, *, /, etc.)
func (p *Parser) parseBinaryExpression(left ast.Expression) ast.Expression {
	expression := &ast.BinaryExpression{
		Token:    p.curToken,
		Operator: p.curToken.Literal,
		Left:     left,
	}

	precedence := p.curPrecedence()
	p.nextToken()
	expression.Right = p.parseExpression(precedence)

	return expression
}

// parseAssignmentExpression parses =, +=, -=, etc.
func (p *Parser) parseAssignmentExpression(left ast.Expression) ast.Expression {
	expression := &ast.AssignmentExpression{
		Token:    p.curToken,
		Name:     left,
		Operator: p.curToken.Literal,
	}

	precedence := p.curPrecedence()
	p.nextToken()
	expression.Value = p.parseExpression(precedence)

	return expression
}

// parseCallExpression parses function(args)
func (p *Parser) parseCallExpression(function ast.Expression) ast.Expression {
	exp := &ast.CallExpression{Token: p.curToken, Function: function}
	exp.Arguments = p.parseExpressionList(lexer.RPAREN)
	return exp
}

// parseMemberExpression parses obj.prop or obj[index]
func (p *Parser) parseMemberExpression(left ast.Expression) ast.Expression {
	exp := &ast.MemberExpression{
		Token:  p.curToken,
		Object: left,
	}

	if p.curTokenIs(lexer.LBRACKET) {
		exp.Computed = true
		p.nextToken()
		exp.Property = p.parseExpression(LOWEST)
		if !p.expectPeek(lexer.RBRACKET) {
			return nil
		}
	} else {
		exp.Computed = false
		if !p.expectPeek(lexer.IDENT) {
			return nil
		}
		exp.Property = &ast.Identifier{Token: p.curToken, Value: p.curToken.Literal}
	}

	return exp
}

// ==================== Helpers ====================

// parseExpressionList parses a comma-separated list of expressions
func (p *Parser) parseExpressionList(end lexer.TokenType) []ast.Expression {
	list := []ast.Expression{}

	if p.peekTokenIs(end) {
		p.nextToken()
		return list
	}

	p.nextToken()
	list = append(list, p.parseExpression(LOWEST))

	for p.peekTokenIs(lexer.COMMA) {
		p.nextToken()
		p.nextToken()
		list = append(list, p.parseExpression(LOWEST))
	}

	if !p.expectPeek(end) {
		return nil
	}

	return list
}

// parseSpreadElement parses ...expression
func (p *Parser) parseSpreadElement() ast.Expression {
	spread := &ast.SpreadElement{Token: p.curToken}

	p.nextToken()
	spread.Argument = p.parseExpression(LOWEST)

	return spread
}

// containsYield recursively checks if a block statement contains yield expressions
func (p *Parser) containsYield(block *ast.BlockStatement) bool {
	if block == nil {
		return false
	}

	for _, stmt := range block.Statements {
		if p.statementContainsYield(stmt) {
			return true
		}
	}

	return false
}

// statementContainsYield checks if a statement contains yield
func (p *Parser) statementContainsYield(stmt ast.Statement) bool {
	switch s := stmt.(type) {
	case *ast.ExpressionStatement:
		return p.expressionContainsYield(s.Expression)
	case *ast.ReturnStatement:
		if s.ReturnValue != nil {
			return p.expressionContainsYield(s.ReturnValue)
		}
	case *ast.VariableDeclaration:
		if s.Value != nil {
			return p.expressionContainsYield(s.Value)
		}
	case *ast.ArrayDestructuringDeclaration:
		return p.expressionContainsYield(s.Source)
	case *ast.ObjectDestructuringDeclaration:
		return p.expressionContainsYield(s.Source)
	case *ast.IfStatement:
		if p.expressionContainsYield(s.Condition) {
			return true
		}
		if p.containsYield(s.Consequence) {
			return true
		}
		if s.Alternative != nil && p.containsYield(s.Alternative) {
			return true
		}
	case *ast.WhileStatement:
		if p.expressionContainsYield(s.Condition) {
			return true
		}
		if p.containsYield(s.Body) {
			return true
		}
	case *ast.DoWhileStatement:
		if p.expressionContainsYield(s.Condition) || p.containsYield(s.Body) {
			return true
		}
	case *ast.ForOfStatement:
		if p.expressionContainsYield(s.Iterable) || p.containsYield(s.Body) {
			return true
		}
	case *ast.ForInStatement:
		if p.expressionContainsYield(s.Object) || p.containsYield(s.Body) {
			return true
		}
	case *ast.ForStatement:
		if s.Init != nil && p.statementContainsYield(s.Init) {
			return true
		}
		if s.Condition != nil && p.expressionContainsYield(s.Condition) {
			return true
		}
		if s.Update != nil && p.expressionContainsYield(s.Update) {
			return true
		}
		if p.containsYield(s.Body) {
			return true
		}
	case *ast.ThrowStatement:
		return p.expressionContainsYield(s.Value)
	case *ast.ExportStatement:
		return p.statementContainsYield(s.Statement)
	case *ast.TryCatchStatement:
		return p.containsYield(s.TryBlock) ||
			p.containsYield(s.CatchBlock) ||
			p.containsYield(s.FinallyBlock)
	case *ast.SwitchStatement:
		if p.expressionContainsYield(s.Expr) {
			return true
		}
		for _, clause := range s.Cases {
			if p.expressionContainsYield(clause.Value) || p.containsYield(clause.Body) {
				return true
			}
		}
		return p.containsYield(s.Default)
	}
	return false
}

// expressionContainsYield checks if an expression contains yield
func (p *Parser) expressionContainsYield(expr ast.Expression) bool {
	if expr == nil {
		return false
	}

	switch e := expr.(type) {
	case *ast.YieldExpression:
		return true
	case *ast.CallExpression:
		if p.expressionContainsYield(e.Function) {
			return true
		}
		for _, arg := range e.Arguments {
			if p.expressionContainsYield(arg) {
				return true
			}
		}
	case *ast.BinaryExpression:
		return p.expressionContainsYield(e.Left) || p.expressionContainsYield(e.Right)
	case *ast.UnaryExpression:
		return p.expressionContainsYield(e.Right)
	case *ast.AssignmentExpression:
		return p.expressionContainsYield(e.Name) || p.expressionContainsYield(e.Value)
	case *ast.MemberExpression:
		return p.expressionContainsYield(e.Object) || p.expressionContainsYield(e.Property)
	case *ast.NewExpression:
		if p.expressionContainsYield(e.Class) {
			return true
		}
		for _, arg := range e.Arguments {
			if p.expressionContainsYield(arg) {
				return true
			}
		}
	case *ast.AwaitExpression:
		return p.expressionContainsYield(e.Expression)
	case *ast.SpreadElement:
		return p.expressionContainsYield(e.Argument)
	case *ast.ArrayLiteral:
		for _, elem := range e.Elements {
			if p.expressionContainsYield(elem) {
				return true
			}
		}
	case *ast.MapLiteral:
		for key, value := range e.Pairs {
			if p.expressionContainsYield(key) || p.expressionContainsYield(value) {
				return true
			}
		}
	}
	return false
}

func (p *Parser) validateGeneratorYieldPlacements(block *ast.BlockStatement) {
	if block == nil {
		return
	}
	for _, stmt := range block.Statements {
		p.validateGeneratorYieldStatement(stmt)
	}
}

func (p *Parser) validateGeneratorYieldStatement(stmt ast.Statement) {
	switch s := stmt.(type) {
	case *ast.ExpressionStatement:
		if yield, ok := s.Expression.(*ast.YieldExpression); ok {
			if p.expressionContainsYield(yield.Expression) {
				p.addUnsupportedYieldError()
			}
			return
		}
		p.rejectYieldExpression(s.Expression)
	case *ast.IfStatement:
		p.rejectYieldExpression(s.Condition)
		p.validateGeneratorYieldPlacements(s.Consequence)
		p.validateGeneratorYieldPlacements(s.Alternative)
	case *ast.WhileStatement:
		p.rejectYieldExpression(s.Condition)
		p.validateGeneratorYieldPlacements(s.Body)
	case *ast.DoWhileStatement:
		p.rejectYieldExpression(s.Condition)
		p.validateGeneratorYieldPlacements(s.Body)
	case *ast.ForStatement:
		if p.statementContainsYield(s.Init) {
			p.addUnsupportedYieldError()
		}
		p.rejectYieldExpression(s.Condition)
		p.rejectYieldExpression(s.Update)
		p.validateGeneratorYieldPlacements(s.Body)
	case *ast.ForOfStatement:
		p.rejectYieldExpression(s.Iterable)
		p.validateGeneratorYieldPlacements(s.Body)
	case *ast.ForInStatement:
		p.rejectYieldExpression(s.Object)
		p.validateGeneratorYieldPlacements(s.Body)
	default:
		if p.statementContainsYield(stmt) {
			p.addUnsupportedYieldError()
		}
	}
}

func (p *Parser) rejectYieldExpression(expr ast.Expression) {
	if p.expressionContainsYield(expr) {
		p.addUnsupportedYieldError()
	}
}

func (p *Parser) addUnsupportedYieldError() {
	p.errors = append(p.errors,
		"utpadan (yield) must be a standalone expression statement in a generator function")
}
