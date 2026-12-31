package mysql

import (
	"errors"
	"testing"

	"BanglaCode/src/object"
)

func TestMySQLPureHelpers(t *testing.T) {
	if got, want := BuildDSN("user", "pw", "dbhost", 3306, "app", "utf8mb4", "true"), "user:pw@tcp(dbhost:3306)/app?charset=utf8mb4&parseTime=true"; got != want {
		t.Fatalf("BuildDSN() = %q, want %q", got, want)
	}
	for query, want := range map[string]string{
		" select * from t ": "SELECT",
		"insert into t":     "INSERT",
		"update t set x=1":  "UPDATE",
		"delete from t":     "DELETE",
		"create table t":    "CREATE",
		"alter table t":     "ALTER",
		"drop table t":      "DROP",
		"show tables":       "SHOW",
		"describe t":        "DESCRIBE",
		"desc t":            "DESCRIBE",
		"vacuum":            "UNKNOWN",
	} {
		if got := GetQueryType(query); got != want {
			t.Errorf("GetQueryType(%q) = %q, want %q", query, got, want)
		}
	}
	if got := SanitizeQuery(" \n-- remove me\nSELECT 1;\n"); got != "SELECT 1;" {
		t.Errorf("SanitizeQuery() = %q", got)
	}
	if IsMySQLError(nil) || !IsMySQLError(errors.New("mysql: failure")) || !IsMySQLError(errors.New("Error 1064")) || IsMySQLError(errors.New("unrelated")) {
		t.Error("IsMySQLError did not classify MySQL error strings as expected")
	}
}

func TestMySQLConnectionValidation(t *testing.T) {
	for _, tt := range []struct {
		name string
		conn *object.DBConnection
		ok   bool
	}{
		{"nil", nil, false},
		{"wrong type", &object.DBConnection{DBType: "postgres", Native: new(int)}, false},
		{"missing native", &object.DBConnection{DBType: "mysql"}, false},
		{"valid", &object.DBConnection{DBType: "mysql", Native: new(int)}, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateConnection(tt.conn)
			if (err == nil) != tt.ok {
				t.Fatalf("ValidateConnection() error = %v, want success=%v", err, tt.ok)
			}
		})
	}
}

func TestMySQLValueConversions(t *testing.T) {
	for _, tt := range []struct {
		in   object.Object
		want interface{}
	}{
		{&object.Number{Value: 3.5}, float64(3.5)},
		{&object.String{Value: "text"}, "text"},
		{object.TRUE, true},
		{object.NULL, nil},
		{&object.Array{Elements: []object.Object{&object.Number{Value: 1}}}, "[1]"},
	} {
		if got := objectToGoValue(tt.in); got != tt.want {
			t.Errorf("objectToGoValue(%s) = %#v, want %#v", tt.in.Inspect(), got, tt.want)
		}
	}
	for _, tt := range []struct {
		in   interface{}
		want object.Object
	}{
		{nil, object.NULL},
		{int64(4), &object.Number{Value: 4}},
		{[]byte("bytes"), &object.String{Value: "bytes"}},
		{false, object.FALSE},
	} {
		got := goValueToObject(tt.in)
		if got.Type() != tt.want.Type() || got.Inspect() != tt.want.Inspect() {
			t.Errorf("goValueToObject(%#v) = %s (%s), want %s (%s)", tt.in, got.Inspect(), got.Type(), tt.want.Inspect(), tt.want.Type())
		}
	}
	result := dbResultToMap(&object.DBResult{RowsAffected: 2, LastInsertID: 9, Rows: []map[string]object.Object{{"id": &object.Number{Value: 1}}}})
	rows, ok := result.Pairs["rows"].(*object.Array)
	if !ok || len(rows.Elements) != 1 {
		t.Fatalf("dbResultToMap rows = %#v", result.Pairs["rows"])
	}
	if result.Pairs["rows_affected"].Inspect() != "2" || result.Pairs["last_insert_id"].Inspect() != "9" {
		t.Errorf("dbResultToMap metadata = %#v", result.Pairs)
	}
}

func TestMySQLBuiltinsValidateArgumentsBeforeDatabaseAccess(t *testing.T) {
	tests := []struct {
		name string
		fn   object.BuiltinFunction
		args []object.Object
	}{
		{"connect arity", Builtins["db_jukto_mysql"].Fn, nil},
		{"connect config type", Builtins["db_jukto_mysql"].Fn, []object.Object{&object.String{Value: "not config"}}},
		{"query arity", Builtins["db_query_mysql"].Fn, []object.Object{&object.DBConnection{}}},
		{"query connection type", Builtins["db_query_mysql"].Fn, []object.Object{&object.String{Value: "not conn"}, &object.String{Value: "SELECT 1"}}},
		{"query string type", Builtins["db_query_mysql"].Fn, []object.Object{&object.DBConnection{}, &object.Number{Value: 1}}},
		{"prepared params type", Builtins["db_proshno_mysql"].Fn, []object.Object{&object.DBConnection{}, &object.String{Value: "SELECT ?"}, &object.String{Value: "not array"}}},
		{"close connection type", Builtins["db_bandho_mysql"].Fn, []object.Object{&object.String{Value: "not conn"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, ok := tt.fn(tt.args...).(*object.Error); !ok {
				t.Fatal("builtin did not return an argument validation error")
			}
		})
	}
}
