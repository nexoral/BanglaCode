package builtins

import (
	"BanglaCode/src/object"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

func TestFileWatcherCanStopItself(t *testing.T) {
	path := filepath.Join(t.TempDir(), "watch.txt")
	if err := os.WriteFile(path, []byte("initial"), 0644); err != nil {
		t.Fatalf("create watched file: %v", err)
	}

	var watcherRef atomic.Pointer[object.Map]
	callbackStopResult := make(chan object.Object, 1)
	previousEvalFunc := EvalFunc
	EvalFunc = func(_ *object.Function, _ []object.Object) object.Object {
		watcher := watcherRef.Load()
		if watcher == nil {
			callbackStopResult <- newError("watcher reference not initialized")
			return object.NULL
		}
		callbackStopResult <- Builtins["file_dekhun_bondho"].Fn(watcher)
		return object.NULL
	}
	defer func() {
		EvalFunc = previousEvalFunc
	}()

	watcherResult := Builtins["file_dekhun"].Fn(
		&object.String{Value: path},
		&object.Function{},
	)
	watcher, ok := watcherResult.(*object.Map)
	if !ok {
		t.Fatalf("expected watcher MAP, got %T (%v)", watcherResult, watcherResult)
	}
	watcherRef.Store(watcher)

	fileWatchers.Lock()
	state := fileWatchers.states[watcher]
	fileWatchers.Unlock()
	if state == nil {
		t.Fatal("watcher state was not registered")
	}
	defer func() {
		Builtins["file_dekhun_bondho"].Fn(watcher)
		select {
		case <-state.done:
		case <-time.After(3 * time.Second):
		}
	}()

	futureModTime := time.Now().Add(2 * time.Second)
	if err := os.Chtimes(path, futureModTime, futureModTime); err != nil {
		t.Fatalf("update watched file timestamp: %v", err)
	}

	select {
	case result := <-callbackStopResult:
		if result != object.TRUE {
			t.Fatalf("callback self-stop returned %v, want TRUE", result)
		}
	case <-time.After(4 * time.Second):
		t.Fatal("callback self-stop did not return")
	}

	select {
	case <-state.done:
	case <-time.After(3 * time.Second):
		t.Fatal("watcher did not shut down after callback self-stop")
	}

	fileWatchers.Lock()
	registered := fileWatchers.states[watcher]
	fileWatchers.Unlock()
	if registered != nil {
		t.Fatal("stopped watcher state remained registered")
	}
	if active, ok := watcher.Pairs["active"].(*object.Boolean); !ok || active.Value {
		t.Fatal("watcher should be inactive after self-stop")
	}
}
