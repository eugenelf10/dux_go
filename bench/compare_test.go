package bench

import (
	"net/http"
	"strings"
	"testing"

	"github.com/eugenelf10/dux_go"
	"github.com/julienschmidt/httprouter"
)

var routeReplacer = strings.NewReplacer("{", ":", "}", "")

func BenchmarkCompare(b *testing.B) {
	b.Run("dux", func(b *testing.B) {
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
					b.Fatalf("dux: no match for %q", p)
				}
			}
		}
	})

	b.Run("httprouter", func(b *testing.B) {
		r := httprouter.New()
		handle := func(http.ResponseWriter, *http.Request, httprouter.Params) {}
		for _, route := range benchPatternRoutes {
			r.GET(routeReplacer.Replace(route), handle)
		}

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			for _, p := range benchMatchPaths {
				handler, _, tsr := r.Lookup("GET", p)
				if handler == nil || tsr {
					b.Fatalf("httprouter: no match for %q", p)
				}
			}
		}
	})
}
