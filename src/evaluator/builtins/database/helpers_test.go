package database

import (
	"testing"

	"BanglaCode/src/object"
)

func TestObjectConversions(t *testing.T) {
	tests := []struct {
		name string
		in   interface{}
		want object.Object
	}{
		{"nil", nil, object.NULL},
		{"integer", int(7), &object.Number{Value: 7}},
		{"float", float64(2.5), &object.Number{Value: 2.5}},
		{"string", "hello", &object.String{Value: "hello"}},
		{"bytes", []byte("bytes"), &object.String{Value: "bytes"}},
		{"boolean", true, object.TRUE},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := toObject(tt.in)
			if got.Type() != tt.want.Type() || got.Inspect() != tt.want.Inspect() {
				t.Fatalf("toObject(%#v) = %s (%s), want %s (%s)", tt.in, got.Inspect(), got.Type(), tt.want.Inspect(), tt.want.Type())
			}
		})
	}

	fromTests := []struct {
		in   object.Object
		want interface{}
	}{
		{&object.Number{Value: 3.5}, float64(3.5)},
		{&object.String{Value: "value"}, "value"},
		{object.TRUE, true},
		{object.NULL, nil},
		{&object.Array{Elements: []object.Object{&object.Number{Value: 1}}}, "[1]"},
	}
	for _, tt := range fromTests {
		if got := fromObject(tt.in); got != tt.want {
			t.Errorf("fromObject(%s) = %#v, want %#v", tt.in.Inspect(), got, tt.want)
		}
	}
}

func TestConfigExtractionAndRows(t *testing.T) {
	config := &object.Map{Pairs: map[string]object.Object{
		"host":     &object.String{Value: "db.local"},
		"port":     &object.Number{Value: 5432},
		"bad_host": &object.Number{Value: 9},
	}}
	if got := extractConfigString(config, "host", "localhost"); got != "db.local" {
		t.Fatalf("extractConfigString() = %q", got)
	}
	if got := extractConfigString(config, "bad_host", "localhost"); got != "localhost" {
		t.Fatalf("wrong-typed string config = %q, want fallback", got)
	}
	if got := extractConfigNumber(config, "port", 1); got != 5432 {
		t.Fatalf("extractConfigNumber() = %v", got)
	}
	if got := extractConfigNumber(config, "missing", 1); got != 1 {
		t.Fatalf("missing number config = %v, want fallback", got)
	}

	row := convertRow([]string{"name", "age", "active", "nullable"}, []interface{}{"A", int64(4), true, nil})
	if row["name"].Inspect() != "A" || row["age"].Inspect() != "4" || row["active"] != object.TRUE || row["nullable"] != object.NULL {
		t.Fatalf("convertRow() = %#v", row)
	}
}

func TestValidateConnection(t *testing.T) {
	if _, err := validateConnection(&object.String{Value: "not a connection"}, "postgres"); err == nil {
		t.Fatal("expected non-connection error")
	}
	if _, err := validateConnection(&object.DBConnection{DBType: "mysql"}, "postgres"); err == nil {
		t.Fatal("expected database type mismatch")
	}
	if conn, err := validateConnection(&object.DBConnection{DBType: "postgres"}, ""); err != nil || conn.DBType != "postgres" {
		t.Fatalf("empty expected type should accept connection: conn=%v err=%v", conn, err)
	}
}

func TestUnifiedBuiltinsRejectUnsupportedTypes(t *testing.T) {
	call := func(name string, args ...object.Object) *object.Error {
		t.Helper()
		result := Builtins[name].Fn(args...)
		err, ok := result.(*object.Error)
		if !ok {
			t.Fatalf("%s returned %T, want error", name, result)
		}
		return err
	}

	if err := call("db_jukto", &object.String{Value: "sqlite"}, &object.Map{Pairs: map[string]object.Object{}}); err == nil {
		t.Fatal("unsupported database type was accepted")
	}
	if err := call("db_jukto", &object.Number{Value: 1}, &object.Map{Pairs: map[string]object.Object{}}); err == nil {
		t.Fatal("invalid database type argument was accepted")
	}
	if err := call("db_query", &object.DBConnection{DBType: "mongodb"}, &object.String{Value: "SELECT 1"}); err == nil {
		t.Fatal("SQL query accepted for MongoDB connection")
	}
	if err := call("db_exec", &object.DBConnection{DBType: "redis"}, &object.String{Value: "UPDATE t"}); err == nil {
		t.Fatal("SQL statement accepted for Redis connection")
	}
	if err := call("db_proshno", &object.DBConnection{DBType: "unknown"}, &object.String{Value: "SELECT ?"}, &object.Array{}); err == nil {
		t.Fatal("unsupported prepared-query connection type was accepted")
	}
	if err := call("db_bandho", &object.DBConnection{DBType: "unknown"}); err == nil {
		t.Fatal("unsupported close connection type was accepted")
	}
}
