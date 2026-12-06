package bench

import (
	"net/http"
	"strings"
	"testing"

	"github.com/eugenelf10/dux_go"
	"github.com/julienschmidt/httprouter"
)

var routeReplacer = strings.NewReplacer("{", ":", "}", "")

var benchHandle = func(http.ResponseWriter, *http.Request, httprouter.Params) {}

func BenchmarkCompare(b *testing.B) {
	b.Run("dux", func(b *testing.B) {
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
					b.Fatalf("dux: no match for %q", p)
				}
			}
		}
	})

	b.Run("httprouter", func(b *testing.B) {
		r := httprouter.New()
		for _, route := range benchPatternRoutes {
			r.GET(routeReplacer.Replace(route), benchHandle)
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
