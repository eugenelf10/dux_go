package benchcmp

import (
	"fmt"
	"net/http"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/eugenelf10/dux_go"
	"github.com/julienschmidt/httprouter"
)

var benchPatternRoutes = [...]string{
	"/authorizations",
	"/authorizations/{p1}",
	"/applications/{p1}/tokens/{p2}",
	"/events",
	"/repos/{p1}/{p2}/events",
	"/networks/{p1}/{p2}/events",
	"/orgs/{p1}/events",
	"/users/{p1}/received_events",
	"/users/{p1}/received_events/public",
	"/users/{p1}/events",
	"/users/{p1}/events/public",
	"/users/{p1}/events/orgs/{p2}",
	"/feeds",
	"/notifications",
	"/repos/{p1}/{p2}/notifications",
	"/notifications/threads/{p1}",
	"/notifications/threads/{p1}/subscription",
	"/repos/{p1}/{p2}/stargazers",
	"/users/{p1}/starred",
	"/user/starred",
	"/user/starred/{p1}/{p2}",
	"/repos/{p1}/{p2}/subscribers",
	"/users/{p1}/subscriptions",
	"/user/subscriptions",
	"/repos/{p1}/{p2}/subscription",
	"/user/subscriptions/{p1}/{p2}",
	"/users/{p1}/gists",
	"/gists",
	"/gists/{p1}",
	"/gists/{p1}/star",
	"/repos/{p1}/{p2}/git/blobs/{p3}",
	"/repos/{p1}/{p2}/git/commits/{p3}",
	"/repos/{p1}/{p2}/git/refs",
	"/repos/{p1}/{p2}/git/tags/{p3}",
	"/repos/{p1}/{p2}/git/trees/{p3}",
	"/issues",
	"/user/issues",
	"/orgs/{p1}/issues",
	"/repos/{p1}/{p2}/issues",
	"/repos/{p1}/{p2}/issues/{p3}",
	"/repos/{p1}/{p2}/assignees",
	"/repos/{p1}/{p2}/assignees/{p3}",
	"/repos/{p1}/{p2}/issues/{p3}/comments",
	"/repos/{p1}/{p2}/issues/{p3}/events",
	"/repos/{p1}/{p2}/labels",
	"/repos/{p1}/{p2}/labels/{p3}",
	"/repos/{p1}/{p2}/issues/{p3}/labels",
	"/repos/{p1}/{p2}/milestones/{p3}/labels",
	"/repos/{p1}/{p2}/milestones",
	"/repos/{p1}/{p2}/milestones/{p3}",
	"/emojis",
	"/gitignore/templates",
	"/gitignore/templates/{p1}",
	"/meta",
	"/rate_limit",
	"/users/{p1}/orgs",
	"/user/orgs",
	"/orgs/{p1}",
	"/orgs/{p1}/members",
	"/orgs/{p1}/members/{p2}",
	"/orgs/{p1}/public_members",
	"/orgs/{p1}/public_members/{p2}",
	"/orgs/{p1}/teams",
	"/teams/{p1}",
	"/teams/{p1}/members",
	"/teams/{p1}/members/{p2}",
	"/teams/{p1}/repos",
	"/teams/{p1}/repos/{p2}/{p3}",
	"/user/teams",
	"/repos/{p1}/{p2}/pulls",
	"/repos/{p1}/{p2}/pulls/{p3}",
	"/repos/{p1}/{p2}/pulls/{p3}/commits",
	"/repos/{p1}/{p2}/pulls/{p3}/files",
	"/repos/{p1}/{p2}/pulls/{p3}/merge",
	"/repos/{p1}/{p2}/pulls/{p3}/comments",
	"/user/repos",
	"/users/{p1}/repos",
	"/orgs/{p1}/repos",
	"/repositories",
	"/repos/{p1}/{p2}",
	"/repos/{p1}/{p2}/contributors",
	"/repos/{p1}/{p2}/languages",
	"/repos/{p1}/{p2}/teams",
	"/repos/{p1}/{p2}/tags",
	"/repos/{p1}/{p2}/branches",
	"/repos/{p1}/{p2}/branches/{p3}",
	"/repos/{p1}/{p2}/collaborators",
	"/repos/{p1}/{p2}/collaborators/{p3}",
	"/repos/{p1}/{p2}/comments",
	"/repos/{p1}/{p2}/commits/{p3}/comments",
	"/repos/{p1}/{p2}/commits",
	"/repos/{p1}/{p2}/commits/{p3}",
	"/repos/{p1}/{p2}/readme",
	"/repos/{p1}/{p2}/keys",
	"/repos/{p1}/{p2}/keys/{p3}",
	"/repos/{p1}/{p2}/downloads",
	"/repos/{p1}/{p2}/downloads/{p3}",
	"/repos/{p1}/{p2}/forks",
	"/repos/{p1}/{p2}/hooks",
	"/repos/{p1}/{p2}/hooks/{p3}",
	"/repos/{p1}/{p2}/releases",
	"/repos/{p1}/{p2}/releases/{p3}",
	"/repos/{p1}/{p2}/releases/{p3}/assets",
	"/repos/{p1}/{p2}/stats/contributors",
	"/repos/{p1}/{p2}/stats/commit_activity",
	"/repos/{p1}/{p2}/stats/code_frequency",
	"/repos/{p1}/{p2}/stats/participation",
	"/repos/{p1}/{p2}/stats/punch_card",
	"/repos/{p1}/{p2}/statuses/{p3}",
	"/search/repositories",
	"/search/code",
	"/search/issues",
	"/search/users",
	"/legacy/issues/search/{p1}/{p2}/{p3}/{p4}",
	"/legacy/repos/search/{p1}",
	"/legacy/user/search/{p1}",
	"/legacy/user/email/{p1}",
	"/users/{p1}",
	"/user",
	"/users",
	"/user/emails",
	"/users/{p1}/followers",
	"/user/followers",
	"/users/{p1}/following",
	"/user/following",
	"/user/following/{p1}",
	"/users/{p1}/following/{p2}",
	"/users/{p1}/keys",
	"/user/keys",
	"/user/keys/{p1}",
}

var benchMatchPaths = [...]string{
	"/authorizations",
	"/authorizations/p1",
	"/applications/p1/tokens/p2",
	"/events",
	"/repos/p1/p2/events",
	"/networks/p1/p2/events",
	"/orgs/p1/events",
	"/users/p1/received_events",
	"/users/p1/received_events/public",
	"/users/p1/events",
	"/users/p1/events/public",
	"/users/p1/events/orgs/p2",
	"/feeds",
	"/notifications",
	"/repos/p1/p2/notifications",
	"/notifications/threads/p1",
	"/notifications/threads/p1/subscription",
	"/repos/p1/p2/stargazers",
	"/users/p1/starred",
	"/user/starred",
	"/user/starred/p1/p2",
	"/repos/p1/p2/subscribers",
	"/users/p1/subscriptions",
	"/user/subscriptions",
	"/repos/p1/p2/subscription",
	"/user/subscriptions/p1/p2",
	"/users/p1/gists",
	"/gists",
	"/gists/p1",
	"/gists/p1/star",
	"/repos/p1/p2/git/blobs/p3",
	"/repos/p1/p2/git/commits/p3",
	"/repos/p1/p2/git/refs",
	"/repos/p1/p2/git/tags/p3",
	"/repos/p1/p2/git/trees/p3",
	"/issues",
	"/user/issues",
	"/orgs/p1/issues",
	"/repos/p1/p2/issues",
	"/repos/p1/p2/issues/p3",
	"/repos/p1/p2/assignees",
	"/repos/p1/p2/assignees/p3",
	"/repos/p1/p2/issues/p3/comments",
	"/repos/p1/p2/issues/p3/events",
	"/repos/p1/p2/labels",
	"/repos/p1/p2/labels/p3",
	"/repos/p1/p2/issues/p3/labels",
	"/repos/p1/p2/milestones/p3/labels",
	"/repos/p1/p2/milestones",
	"/repos/p1/p2/milestones/p3",
	"/emojis",
	"/gitignore/templates",
	"/gitignore/templates/p1",
	"/meta",
	"/rate_limit",
	"/users/p1/orgs",
	"/user/orgs",
	"/orgs/p1",
	"/orgs/p1/members",
	"/orgs/p1/members/p2",
	"/orgs/p1/public_members",
	"/orgs/p1/public_members/p2",
	"/orgs/p1/teams",
	"/teams/p1",
	"/teams/p1/members",
	"/teams/p1/members/p2",
	"/teams/p1/repos",
	"/teams/p1/repos/p2/p3",
	"/user/teams",
	"/repos/p1/p2/pulls",
	"/repos/p1/p2/pulls/p3",
	"/repos/p1/p2/pulls/p3/commits",
	"/repos/p1/p2/pulls/p3/files",
	"/repos/p1/p2/pulls/p3/merge",
	"/repos/p1/p2/pulls/p3/comments",
	"/user/repos",
	"/users/p1/repos",
	"/orgs/p1/repos",
	"/repositories",
	"/repos/p1/p2",
	"/repos/p1/p2/contributors",
	"/repos/p1/p2/languages",
	"/repos/p1/p2/teams",
	"/repos/p1/p2/tags",
	"/repos/p1/p2/branches",
	"/repos/p1/p2/branches/p3",
	"/repos/p1/p2/collaborators",
	"/repos/p1/p2/collaborators/p3",
	"/repos/p1/p2/comments",
	"/repos/p1/p2/commits/p3/comments",
	"/repos/p1/p2/commits",
	"/repos/p1/p2/commits/p3",
	"/repos/p1/p2/readme",
	"/repos/p1/p2/keys",
	"/repos/p1/p2/keys/p3",
	"/repos/p1/p2/downloads",
	"/repos/p1/p2/downloads/p3",
	"/repos/p1/p2/forks",
	"/repos/p1/p2/hooks",
	"/repos/p1/p2/hooks/p3",
	"/repos/p1/p2/releases",
	"/repos/p1/p2/releases/p3",
	"/repos/p1/p2/releases/p3/assets",
	"/repos/p1/p2/stats/contributors",
	"/repos/p1/p2/stats/commit_activity",
	"/repos/p1/p2/stats/code_frequency",
	"/repos/p1/p2/stats/participation",
	"/repos/p1/p2/stats/punch_card",
	"/repos/p1/p2/statuses/p3",
	"/search/repositories",
	"/search/code",
	"/search/issues",
	"/search/users",
	"/legacy/issues/search/p1/p2/p3/p4",
	"/legacy/repos/search/p1",
	"/legacy/user/search/p1",
	"/legacy/user/email/p1",
	"/users/p1",
	"/user",
	"/users",
	"/user/emails",
	"/users/p1/followers",
	"/user/followers",
	"/users/p1/following",
	"/user/following",
	"/user/following/p1",
	"/users/p1/following/p2",
	"/users/p1/keys",
	"/user/keys",
	"/user/keys/p1",
}

var routeReplacer = strings.NewReplacer("{", ":", "}", "")

func newDuxRouter(b *testing.B) *duxgo.Router[bool] {
	b.Helper()
	r := &duxgo.Router[bool]{}
	for _, route := range benchPatternRoutes {
		if err := r.Insert(route, true); err != nil {
			b.Fatalf("insert %q: %v", route, err)
		}
	}
	return r
}

func newHTTPRouter(b *testing.B) *httprouter.Router {
	b.Helper()
	r := httprouter.New()
	handle := func(http.ResponseWriter, *http.Request, httprouter.Params) {}
	for _, route := range benchPatternRoutes {
		r.GET(routeReplacer.Replace(route), handle)
	}
	return r
}

type sample struct {
	ns    int64
	index int
}

type measure struct {
	mean   int64
	median int64
	min    int64
	max    int64
	p90    int64
	p99    int64
	allocs float64
	worst  []sample
}

func runSweep(b *testing.B, sweep func(), allocSweep func()) measure {
	b.ResetTimer()
	times := make([]int64, b.N)
	worst := make([]sample, b.N)
	for i := 0; i < b.N; i++ {
		start := time.Now()
		sweep()
		ns := time.Since(start).Nanoseconds()
		times[i] = ns
		worst[i] = sample{ns: ns, index: i}
	}
	b.StopTimer()

	sorted := append([]int64(nil), times...)
	slices.Sort(sorted)
	sort.Slice(worst, func(i, j int) bool { return worst[i].ns > worst[j].ns })
	var sum int64
	for _, ns := range times {
		sum += ns
	}
	n := len(times)
	top := 10
	if len(worst) < top {
		top = len(worst)
	}
	return measure{
		mean:   sum / int64(n),
		median: sorted[n/2],
		min:    sorted[0],
		max:    sorted[n-1],
		p90:    sorted[n*90/100],
		p99:    sorted[n*99/100],
		allocs: testing.AllocsPerRun(100, allocSweep),
		worst:  worst[:top],
	}
}

func printMeasure(m measure) {
	fmt.Printf("  mean:   %7d ns\n", m.mean)
	fmt.Printf("  median: %7d ns\n", m.median)
	fmt.Printf("  min:    %7d ns\n", m.min)
	fmt.Printf("  max:    %7d ns\n", m.max)
	fmt.Printf("  p90:    %7d ns\n", m.p90)
	fmt.Printf("  p99:    %7d ns\n", m.p99)
	fmt.Printf("  allocs: %7.1f\n", m.allocs)
	fmt.Printf("  worst:\n")
	for i, w := range m.worst {
		fmt.Printf("    %2d: %7d ns, index: %6d\n", i+1, w.ns, w.index)
	}
}

func benchSweep(b *testing.B, name string, setup func(*testing.B) func(), alloc func()) {
	sweep := setup(b)
	for range 1000 {
		sweep()
	}

	m := runSweep(b, sweep, alloc)
	if b.N == 100000 {
		fmt.Printf("Compare Routers/%s (%d routes, %d paths/sweep, %d samples)\n",
			name, len(benchPatternRoutes), len(benchMatchPaths), b.N)
		printMeasure(m)
	}
}

func BenchmarkCompare(b *testing.B) {
	b.Run("dux", func(b *testing.B) {
		r := newDuxRouter(b)
		sweep := func() {
			for _, p := range benchMatchPaths {
				v, _, ok := r.Match(p)
				if !ok || !v {
					b.Fatalf("dux: no match for %q", p)
				}
			}
		}
		benchSweep(b, "dux", func(*testing.B) func() { return sweep }, sweep)
	})

	b.Run("httprouter", func(b *testing.B) {
		r := newHTTPRouter(b)
		sweep := func() {
			for _, p := range benchMatchPaths {
				handle, _, tsr := r.Lookup("GET", p)
				if handle == nil || tsr {
					b.Fatalf("httprouter: no match for %q", p)
				}
			}
		}
		benchSweep(b, "httprouter", func(*testing.B) func() { return sweep }, sweep)
	})
}
