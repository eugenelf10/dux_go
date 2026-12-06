package duxgo

import (
	"testing"
)

type routerParam struct {
	key   string
	value string
}

func checkRouterParams(t *testing.T, got []Param, want []routerParam) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("got %d params, want %d", len(got), len(want))
	}
	for i, p := range want {
		if got[i].Key() != p.key || got[i].Value() != p.value {
			t.Errorf("param %d = %s=%s, want %s=%s", i, got[i].Key(), got[i].Value(), p.key, p.value)
		}
	}
}
