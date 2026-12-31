package evaluator

import (
	"BanglaCode/src/ast"
	"BanglaCode/src/object"
)

type yieldResult struct {
	Value object.Object
}

type generatorExecution struct {
	frames []*generatorFrame
}

type generatorFrame struct {
	node      ast.Node
	env       *object.Environment
	index     int
	phase     int
	loopEnv   *object.Environment
	values    []object.Object
	valueName *ast.Identifier
}

func (yr *yieldResult) Type() object.ObjectType { return object.GENERATOR_OBJ }
func (yr *yieldResult) Inspect() string         { return "yield " + yr.Value.Inspect() }

func evalGeneratorFunction(fn *object.Function, args []object.Object, env *object.Environment) object.Object {
	extendedEnv := extendFunctionEnv(fn, args)
	return &object.Generator{
		Function: fn,
		Env:      extendedEnv,
		State:    "suspended",
		Value:    object.NULL,
		Index:    0,
		Done:     false,
	}
}

func generatorNext(gen *object.Generator) *object.Map {
	if gen.Done {
		return generatorResult(object.NULL, true)
	}

	gen.State = "executing"
	execution, ok := gen.ExecutionState.(*generatorExecution)
	if !ok {
		execution = &generatorExecution{
			frames: []*generatorFrame{{node: gen.Function.Body, env: gen.Env}},
		}
		gen.ExecutionState = execution
	}

	for len(execution.frames) > 0 {
		result := stepGeneratorFrame(execution)
		switch value := result.(type) {
		case *yieldResult:
			gen.State = "suspended"
			gen.Value = value.Value
			return generatorResult(value.Value, false)
		case *object.ReturnValue, *object.Error, *object.Exception:
			return finishGenerator(gen, result)
		case *object.Break, *object.Continue:
			handleGeneratorLoopControl(execution, result)
		}
		if isError(result) {
			return finishGenerator(gen, result)
		}
	}
	return finishGenerator(gen, object.NULL)
}

func stepGeneratorFrame(execution *generatorExecution) object.Object {
	frame := execution.frames[len(execution.frames)-1]

	switch node := frame.node.(type) {
	case *ast.BlockStatement:
		if frame.index >= len(node.Statements) {
			execution.frames = execution.frames[:len(execution.frames)-1]
			return nil
		}
		stmt := node.Statements[frame.index]
		frame.index++
		return stepGeneratorStatement(stmt, frame.env, execution)
	case *ast.WhileStatement:
		condition := Eval(node.Condition, frame.env)
		if isError(condition) || isException(condition) {
			return condition
		}
		if !isTruthy(condition) {
			execution.frames = execution.frames[:len(execution.frames)-1]
			return nil
		}
		pushGeneratorBlock(execution, node.Body, frame.env)
	case *ast.DoWhileStatement:
		if frame.phase != 2 {
			frame.phase = 2
			pushGeneratorBlock(execution, node.Body, frame.env)
			return nil
		}
		condition := Eval(node.Condition, frame.env)
		if isError(condition) || isException(condition) {
			return condition
		}
		if isTruthy(condition) {
			frame.phase = 0
		} else {
			execution.frames = execution.frames[:len(execution.frames)-1]
		}
	case *ast.ForStatement:
		return stepGeneratorFor(frame, node, execution)
	case *ast.ForOfStatement:
		return stepGeneratorIterable(frame, node.Body, execution)
	case *ast.ForInStatement:
		return stepGeneratorIterable(frame, node.Body, execution)
	}
	return nil
}

func stepGeneratorStatement(stmt ast.Statement, env *object.Environment, execution *generatorExecution) object.Object {
	switch s := stmt.(type) {
	case *ast.BlockStatement:
		pushGeneratorBlock(execution, s, env)
	case *ast.ExpressionStatement:
		return evalGeneratorExpression(s.Expression, &object.Generator{Env: env})
	case *ast.VariableDeclaration:
		value := evalGeneratorExpression(s.Value, &object.Generator{Env: env})
		if _, ok := value.(*yieldResult); ok {
			return value
		}
		if isError(value) || isException(value) {
			return value
		}
		if s.IsConstant {
			env.SetConstant(s.Name.Value, value)
		} else if s.IsGlobal {
			env.SetGlobal(s.Name.Value, value)
		} else {
			env.Set(s.Name.Value, value)
		}
	case *ast.ReturnStatement:
		value := Eval(s.ReturnValue, env)
		if isError(value) || isException(value) {
			return value
		}
		return &object.ReturnValue{Value: value}
	case *ast.IfStatement:
		condition := Eval(s.Condition, env)
		if isError(condition) || isException(condition) {
			return condition
		}
		if isTruthy(condition) {
			pushGeneratorBlock(execution, s.Consequence, env)
		} else if s.Alternative != nil {
			pushGeneratorBlock(execution, s.Alternative, env)
		}
	case *ast.WhileStatement, *ast.DoWhileStatement:
		execution.frames = append(execution.frames, &generatorFrame{node: stmt, env: env})
	case *ast.ForStatement:
		loopEnv := object.NewEnclosedEnvironment(env)
		if s.Init != nil {
			if result := stepGeneratorStatement(s.Init, loopEnv, execution); result != nil {
				return result
			}
		}
		execution.frames = append(execution.frames, &generatorFrame{node: s, env: env, loopEnv: loopEnv})
	case *ast.ForOfStatement:
		iterable := Eval(s.Iterable, env)
		if isError(iterable) || isException(iterable) {
			return iterable
		}
		values, err := toForOfElements(iterable)
		if err != nil {
			return err
		}
		execution.frames = append(execution.frames, &generatorFrame{
			node: s, env: env, loopEnv: object.NewEnclosedEnvironment(env), values: values, valueName: s.VarName,
		})
	case *ast.ForInStatement:
		target := Eval(s.Object, env)
		if isError(target) || isException(target) {
			return target
		}
		values, err := toForInKeys(target)
		if err != nil {
			return err
		}
		execution.frames = append(execution.frames, &generatorFrame{
			node: s, env: env, loopEnv: object.NewEnclosedEnvironment(env), values: values, valueName: s.VarName,
		})
	default:
		return Eval(stmt, env)
	}
	return nil
}

func stepGeneratorFor(frame *generatorFrame, stmt *ast.ForStatement, execution *generatorExecution) object.Object {
	switch frame.phase {
	case 0:
		if stmt.Condition != nil {
			condition := Eval(stmt.Condition, frame.loopEnv)
			if isError(condition) || isException(condition) {
				return condition
			}
			if !isTruthy(condition) {
				execution.frames = execution.frames[:len(execution.frames)-1]
				return nil
			}
		}
		frame.phase = 1
		pushGeneratorBlock(execution, stmt.Body, frame.loopEnv)
	case 1:
		frame.phase = 2
	case 2:
		if stmt.Update != nil {
			result := Eval(stmt.Update, frame.loopEnv)
			if isError(result) || isException(result) {
				return result
			}
		}
		frame.phase = 0
	}
	return nil
}

func stepGeneratorIterable(frame *generatorFrame, body *ast.BlockStatement, execution *generatorExecution) object.Object {
	if frame.index >= len(frame.values) {
		execution.frames = execution.frames[:len(execution.frames)-1]
		return nil
	}
	frame.loopEnv.Set(frame.valueName.Value, frame.values[frame.index])
	frame.index++
	pushGeneratorBlock(execution, body, frame.loopEnv)
	return nil
}

func pushGeneratorBlock(execution *generatorExecution, block *ast.BlockStatement, env *object.Environment) {
	if block != nil {
		execution.frames = append(execution.frames, &generatorFrame{node: block, env: env})
	}
}

func handleGeneratorLoopControl(execution *generatorExecution, result object.Object) {
	for i := len(execution.frames) - 1; i >= 0; i-- {
		frame := execution.frames[i]
		switch frame.node.(type) {
		case *ast.WhileStatement:
			execution.frames = execution.frames[:i+1]
			if result.Type() == object.BREAK_OBJ {
				execution.frames = execution.frames[:i]
			}
			return
		case *ast.DoWhileStatement:
			execution.frames = execution.frames[:i+1]
			if result.Type() == object.BREAK_OBJ {
				execution.frames = execution.frames[:i]
			} else {
				frame.phase = 2
			}
			return
		case *ast.ForStatement:
			execution.frames = execution.frames[:i+1]
			if result.Type() == object.BREAK_OBJ {
				execution.frames = execution.frames[:i]
			} else {
				frame.phase = 2
			}
			return
		case *ast.ForOfStatement, *ast.ForInStatement:
			execution.frames = execution.frames[:i+1]
			if result.Type() == object.BREAK_OBJ {
				execution.frames = execution.frames[:i]
			}
			return
		}
	}
	execution.frames = nil
}

func finishGenerator(gen *object.Generator, value object.Object) *object.Map {
	gen.Done = true
	gen.State = "completed"
	if returnValue, ok := value.(*object.ReturnValue); ok {
		value = returnValue.Value
	}
	gen.Value = value
	gen.ExecutionState = nil
	if exception, ok := value.(*object.Exception); ok {
		return &object.Map{
			Pairs: map[string]object.Object{
				"value": &object.String{Value: exception.Inspect()},
				"done":  object.TRUE,
			},
		}
	}
	return generatorResult(value, true)
}

func generatorReturn(gen *object.Generator, value object.Object) *object.Map {
	if value == nil {
		value = object.NULL
	}
	gen.Done = true
	gen.State = "completed"
	gen.Value = value
	gen.ExecutionState = nil
	return generatorResult(value, true)
}

func generatorThrow(gen *object.Generator, thrown object.Object) object.Object {
	if thrown == nil {
		thrown = &object.String{Value: "generator throw"}
	}
	gen.Done = true
	gen.State = "completed"
	gen.ExecutionState = nil
	return &object.Exception{Message: thrown.Inspect(), Value: thrown}
}

func generatorResult(value object.Object, done bool) *object.Map {
	doneObj := object.FALSE
	if done {
		doneObj = object.TRUE
	}
	if value == nil {
		value = object.NULL
	}
	return &object.Map{
		Pairs: map[string]object.Object{
			"value": value,
			"done":  doneObj,
		},
	}
}

func evalGeneratorExpression(expr ast.Expression, gen *object.Generator) object.Object {
	if expr == nil {
		return object.NULL
	}
	switch e := expr.(type) {
	case *ast.YieldExpression:
		var value object.Object = object.NULL
		if e.Expression != nil {
			value = Eval(e.Expression, gen.Env)
			if isError(value) || isException(value) {
				return value
			}
		}
		return &yieldResult{Value: value}
	default:
		return Eval(expr, gen.Env)
	}
}
