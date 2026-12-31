package builtins

import (
	"BanglaCode/src/object"
	"path/filepath"
	"testing"
)

func TestAcheKiReturnsErrorForInvalidPath(t *testing.T) {
	result := Builtins["ache_ki"].Fn(&object.String{Value: "\x00"})
	if _, ok := result.(*object.Error); !ok {
		t.Fatalf("expected ERROR for an invalid path, got %T (%v)", result, result)
	}
}

func TestDirectoryRecursiveOperationsReturnWalkErrors(t *testing.T) {
	missingPath := filepath.Join(t.TempDir(), "missing")
	for _, name := range []string{"directory_ghumao", "directory_akar"} {
		t.Run(name, func(t *testing.T) {
			result := Builtins[name].Fn(&object.String{Value: missingPath})
			if _, ok := result.(*object.Error); !ok {
				t.Fatalf("expected ERROR for missing path, got %T (%v)", result, result)
			}
		})
	}
}
