package postgres

import (
	"errors"
	"testing"

	"BanglaCode/src/object"
)

func TestPostgresPureHelpers(t *testing.T) {
	if got, want := BuildConnectionString("db", 5432, "app", "user", "pw", "disable"), "host=db port=5432 dbname=app user=user password=pw sslmode=disable"; got != want {
		t.Fatalf("BuildConnectionString() = %q, want %q", got, want)
	}
	for _, query := range []string{" SELECT * FROM t", "insert into t values (1)", "UPDATE t SET x=1", "delete from t", "create table t(x int)", "alter table t add x int", "drop table t"} {
		if got := GetQueryType(query); got == "UNKNOWN" {
			t.Errorf("GetQueryType(%q) = UNKNOWN", query)
		}
	}
	if got := GetQueryType("VACUUM"); got != "UNKNOWN" {
		t.Errorf("GetQueryType(VACUUM) = %q", got)
	}
	if got := SanitizeQuery(" \n-- remove me\nSELECT 1;\n -- also remove\n"); got != "SELECT 1;" {
		t.Errorf("SanitizeQuery() = %q", got)
	}
	for query, want := range map[string]string{
		"SELECT * FROM t":                     "SIMPLE",
		"SELECT * FROM a JOIN b ON a.id=b.id": "MEDIUM",
		"SELECT * FROM a JOIN b ON a.id=b.id GROUP BY a.id HAVING count(*) > 1": "MEDIUM",
		"SELECT * FROM a JOIN b JOIN c JOIN d JOIN e":                           "COMPLEX",
	} {
		if got := EstimateQueryComplexity(query); got != want {
			t.Errorf("EstimateQueryComplexity(%q) = %q, want %q", query, got, want)
		}
	}
	if IsPostgresError(nil) || !IsPostgresError(errors.New("pq: bad query")) || !IsPostgresError(errors.New("PostgreSQL unavailable")) || IsPostgresError(errors.New("unrelated")) {
		t.Error("IsPostgresError did not classify PostgreSQL error strings as expected")
	}
}

func TestPostgresConnectionAndURLValidation(t *testing.T) {
	for _, tt := range []struct {
		name string
		conn *object.DBConnection
		ok   bool
	}{
		{"nil", nil, false},
		{"wrong type", &object.DBConnection{DBType: "mysql", Native: new(int)}, false},
		{"missing native", &object.DBConnection{DBType: "postgres"}, false},
		{"valid", &object.DBConnection{DBType: "postgres", Native: new(int)}, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateConnection(tt.conn)
			if (err == nil) != tt.ok {
				t.Fatalf("ValidateConnection() error = %v, want success=%v", err, tt.ok)
			}
		})
	}
	for _, url := range []string{"postgres://u:p@host/db", "postgresql://host/db"} {
		config, err := ParsePostgresURL(url)
		if err != nil || config == nil || len(config.Pairs) != 0 {
			t.Errorf("ParsePostgresURL(%q) = %#v, %v", url, config, err)
		}
	}
	if _, err := ParsePostgresURL("mysql://host/db"); err == nil {
		t.Fatal("non-PostgreSQL URL was accepted")
	}
}

func TestPostgresValueConversions(t *testing.T) {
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

func TestPostgresBuiltinsValidateArgumentsBeforeDatabaseAccess(t *testing.T) {
	tests := []struct {
		name string
		fn   object.BuiltinFunction
		args []object.Object
	}{
		{"connect arity", Builtins["db_jukto_postgres"].Fn, nil},
		{"connect config type", Builtins["db_jukto_postgres"].Fn, []object.Object{&object.String{Value: "not config"}}},
		{"query arity", Builtins["db_query_postgres"].Fn, []object.Object{&object.DBConnection{}}},
		{"query connection type", Builtins["db_query_postgres"].Fn, []object.Object{&object.String{Value: "not conn"}, &object.String{Value: "SELECT 1"}}},
		{"query string type", Builtins["db_query_postgres"].Fn, []object.Object{&object.DBConnection{}, &object.Number{Value: 1}}},
		{"prepared params type", Builtins["db_proshno_postgres"].Fn, []object.Object{&object.DBConnection{}, &object.String{Value: "SELECT $1"}, &object.String{Value: "not array"}}},
		{"close connection type", Builtins["db_bandho_postgres"].Fn, []object.Object{&object.String{Value: "not conn"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.fn(tt.args...)
			if _, ok := result.(*object.Error); !ok {
				t.Fatalf("builtin returned %T, want argument error", result)
			}
		})
	}
}
