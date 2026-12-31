package mongodb

import (
	"errors"
	"testing"

	"BanglaCode/src/object"
	"go.mongodb.org/mongo-driver/bson"
)

func TestMongoObjectBSONConversions(t *testing.T) {
	input := &object.Map{Pairs: map[string]object.Object{
		"number": &object.Number{Value: 4.5},
		"text":   &object.String{Value: "hello"},
		"bool":   object.TRUE,
		"null":   object.NULL,
		"array":  &object.Array{Elements: []object.Object{&object.Number{Value: 1}, &object.String{Value: "two"}, &object.Map{Pairs: map[string]object.Object{"nested": object.FALSE}}}},
	}}
	converted := mapToBSON(input)
	if converted["number"] != float64(4.5) || converted["text"] != "hello" || converted["bool"] != true || converted["null"] != nil {
		t.Fatalf("mapToBSON() = %#v", converted)
	}
	doc := bson.M{
		"int":    int32(3),
		"arr":    []interface{}{int64(2), "item", bson.M{"ok": true}},
		"nested": map[string]interface{}{"null": nil},
	}
	got := bsonToMap(doc)
	if got["int"].Inspect() != "3" {
		t.Errorf("int conversion = %s", got["int"].Inspect())
	}
	arr, ok := got["arr"].(*object.Array)
	if !ok || len(arr.Elements) != 3 || arr.Elements[0].Inspect() != "2" || arr.Elements[1].Inspect() != "item" {
		t.Errorf("array conversion = %#v", got["arr"])
	}
	nested, ok := got["nested"].(*object.Map)
	if !ok || nested.Pairs["null"] != object.NULL {
		t.Errorf("nested map conversion = %#v", got["nested"])
	}
}

func TestMongoConnectionFilterAndErrorHelpers(t *testing.T) {
	for _, tt := range []struct {
		name string
		conn *object.DBConnection
		ok   bool
	}{
		{"nil", nil, false},
		{"wrong type", &object.DBConnection{DBType: "redis", Native: new(int)}, false},
		{"missing native", &object.DBConnection{DBType: "mongodb"}, false},
		{"valid", &object.DBConnection{DBType: "mongodb", Native: new(int)}, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateConnection(tt.conn)
			if (err == nil) != tt.ok {
				t.Fatalf("ValidateConnection() error = %v, want success=%v", err, tt.ok)
			}
		})
	}
	if got := BuildMongoURI("user", "pw", "host", 27017, "app"); got != "mongodb://user:pw@host:27017/app" {
		t.Errorf("authenticated URI = %q", got)
	}
	if got := BuildMongoURI("", "", "host", 27017, "app"); got != "mongodb://host:27017" {
		t.Errorf("unauthenticated URI = %q", got)
	}
	if IsMongoDBError(nil) || !IsMongoDBError(errors.New("BSON decode")) || !IsMongoDBError(errors.New("mongo timeout")) || IsMongoDBError(errors.New("unrelated")) {
		t.Error("IsMongoDBError did not classify MongoDB errors as expected")
	}
	if err := ValidateFilter(nil); err == nil {
		t.Fatal("nil filter was accepted")
	}
	if err := ValidateFilter(&object.Map{Pairs: map[string]object.Object{"$gt": &object.Number{Value: 1}}}); err != nil {
		t.Errorf("known operator rejected: %v", err)
	}
	if err := ValidateFilter(&object.Map{Pairs: map[string]object.Object{"$unknown": object.TRUE}}); err == nil {
		t.Fatal("unknown operator was accepted")
	}
}

func TestMongoBuiltinsValidateArgumentsBeforeDatabaseAccess(t *testing.T) {
	tests := []struct {
		name string
		fn   object.BuiltinFunction
		args []object.Object
	}{
		{"connect arity", Builtins["db_jukto_mongodb"].Fn, nil},
		{"connect config type", Builtins["db_jukto_mongodb"].Fn, []object.Object{&object.String{Value: "not config"}}},
		{"find arity", Builtins["db_khojo_mongodb"].Fn, []object.Object{&object.DBConnection{}}},
		{"find connection type", Builtins["db_khojo_mongodb"].Fn, []object.Object{&object.String{Value: "not conn"}, &object.String{Value: "users"}, &object.Map{Pairs: map[string]object.Object{}}}},
		{"find collection type", Builtins["db_khojo_mongodb"].Fn, []object.Object{&object.DBConnection{}, &object.Number{Value: 1}, &object.Map{Pairs: map[string]object.Object{}}}},
		{"find filter type", Builtins["db_khojo_mongodb"].Fn, []object.Object{&object.DBConnection{}, &object.String{Value: "users"}, &object.String{Value: "not filter"}}},
		{"close connection type", Builtins["db_bandho_mongodb"].Fn, []object.Object{&object.String{Value: "not conn"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, ok := tt.fn(tt.args...).(*object.Error); !ok {
				t.Fatal("builtin did not return an argument validation error")
			}
		})
	}
}
