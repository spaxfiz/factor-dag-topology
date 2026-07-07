package main

import (
	"math"
	"testing"

	"github.com/Knetic/govaluate"
)

func mustEngine(t *testing.T, raw map[string]string) *Engine {
	t.Helper()
	_ = govaluate.EvaluableExpression{}
	e, err := NewEngine(raw)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func TestLinearChain(t *testing.T) {
	e := mustEngine(t, map[string]string{
		"a": "login_count * 2",
		"b": "a + 1",
		"c": "b + a",
	})
	got, err := e.Eval(map[string]interface{}{"login_count": 10.0})
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]float64{"a": 20, "b": 21, "c": 41}
	for k, v := range want {
		if math.Abs(got[k]-v) > 1e-9 {
			t.Errorf("%s = %v, want %v", k, got[k], v)
		}
	}
}

func TestNoDeps(t *testing.T) {
	e := mustEngine(t, map[string]string{
		"x": "login_count + 1",
		"y": "failed_login_count * 3",
	})
	got, err := e.Eval(map[string]interface{}{"login_count": 5.0, "failed_login_count": 2.0})
	if err != nil {
		t.Fatal(err)
	}
	if got["x"] != 6 || got["y"] != 6 {
		t.Errorf("got %v", got)
	}
}
