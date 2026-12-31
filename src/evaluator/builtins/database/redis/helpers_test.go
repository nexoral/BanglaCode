package redis

import (
	"testing"

	"BanglaCode/src/object"
)

func TestRedisConfigHelpersAndConnectionIDs(t *testing.T) {
	config := &object.Map{Pairs: map[string]object.Object{
		"host": &object.String{Value: "cache.local"},
		"port": &object.Number{Value: 6380},
		"bad":  &object.Number{Value: 1},
	}}
	if got := extractString(config, "host", "localhost"); got != "cache.local" {
		t.Errorf("extractString() = %q", got)
	}
	if got := extractString(config, "bad", "fallback"); got != "fallback" {
		t.Errorf("wrong-typed string config = %q, want fallback", got)
	}
	if got := extractString(config, "missing", "fallback"); got != "fallback" {
		t.Errorf("missing string config = %q, want fallback", got)
	}
	if got := extractNumber(config, "port", 6379); got != 6380 {
		t.Errorf("extractNumber() = %v", got)
	}
	if got := extractNumber(config, "missing", 6379); got != 6379 {
		t.Errorf("missing number config = %v, want fallback", got)
	}
	first, second := generateConnID(), generateConnID()
	if first == second || len(first) < len("redis-") || first[:len("redis-")] != "redis-" {
		t.Fatalf("connection IDs not unique/qualified: %q, %q", first, second)
	}
}

func TestRedisBuiltinsValidateArgumentsBeforeDatabaseAccess(t *testing.T) {
	tests := []struct {
		name string
		fn   object.BuiltinFunction
		args []object.Object
	}{
		{"connect arity", Builtins["db_jukto_redis"].Fn, nil},
		{"connect config type", Builtins["db_jukto_redis"].Fn, []object.Object{&object.String{Value: "not config"}}},
		{"set arity", Builtins["db_set_redis"].Fn, []object.Object{&object.DBConnection{}}},
		{"set connection type", Builtins["db_set_redis"].Fn, []object.Object{&object.String{Value: "not conn"}, &object.String{Value: "key"}, &object.String{Value: "value"}}},
		{"set key type", Builtins["db_set_redis"].Fn, []object.Object{&object.DBConnection{}, &object.Number{Value: 1}, &object.String{Value: "value"}}},
		{"set value type", Builtins["db_set_redis"].Fn, []object.Object{&object.DBConnection{}, &object.String{Value: "key"}, &object.Number{Value: 1}}},
		{"set ttl type", Builtins["db_set_redis"].Fn, []object.Object{&object.DBConnection{}, &object.String{Value: "key"}, &object.String{Value: "value"}, &object.String{Value: "not ttl"}}},
		{"get arity", Builtins["db_get_redis"].Fn, []object.Object{&object.DBConnection{}}},
		{"get key type", Builtins["db_get_redis"].Fn, []object.Object{&object.DBConnection{}, &object.Number{Value: 1}}},
		{"close connection type", Builtins["db_bandho_redis"].Fn, []object.Object{&object.String{Value: "not conn"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, ok := tt.fn(tt.args...).(*object.Error); !ok {
				t.Fatal("builtin did not return an argument validation error")
			}
		})
	}
}

func TestRedisBuiltinRejectsInvalidNativeConnection(t *testing.T) {
	result := Builtins["db_get_redis"].Fn(
		&object.DBConnection{DBType: "redis", Native: nil},
		&object.String{Value: "key"},
	)
	err, ok := result.(*object.Error)
	if !ok || err.Message == "" {
		t.Fatalf("invalid native connection result = %#v, want error", result)
	}
}
