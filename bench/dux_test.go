package bench

import (
	"testing"

	"github.com/eugenelf10/dux_go"
	"github.com/julienschmidt/httprouter"
)

func BenchmarkDuxMatch(b *testing.B) {
	r := &duxgo.Router[httprouter.Handle]{}
	for _, route := range benchPatternRoutes {
		if err := r.Insert(route, benchHandle); err != nil {
			b.Fatalf("insert %q: %v", route, err)
		}
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, p := range benchMatchPaths {
			handler, _, ok := r.Match(p)
			if !ok || handler == nil {
				b.Fatalf("no match for %q", p)
			}
		}
	}
}
