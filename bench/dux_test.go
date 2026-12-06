package bench

import (
	"testing"

	"github.com/eugenelf10/dux_go"
)

func BenchmarkDuxMatch(b *testing.B) {
	r := &duxgo.Router[bool]{}
	for _, route := range benchPatternRoutes {
		if err := r.Insert(route, true); err != nil {
			b.Fatalf("insert %q: %v", route, err)
		}
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, p := range benchMatchPaths {
			v, _, ok := r.Match(p)
			if !ok || !v {
				b.Fatalf("no match for %q", p)
			}
		}
	}
}
