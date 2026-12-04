package duxgo

import (
	"fmt"
	"reflect"
	"sort"
	"testing"
	"time"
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

func newBenchRouter(b *testing.B) *Router[bool] {
	b.Helper()
	r := &Router[bool]{}
	for _, route := range benchPatternRoutes {
		if err := r.Insert(route, true); err != nil {
			b.Fatalf("insert %q: %v", route, err)
		}
	}
	return r
}

func BenchmarkMatch(b *testing.B) {
	r := newBenchRouter(b)
	sweep := func() {
		for _, p := range benchMatchPaths {
			ps := r.getParams()
			v, ok := r.MatchInto(p, ps)
			r.putParams(ps)
			if !ok || !v {
				b.Fatalf("no match for %q", p)
			}
		}
	}

	for i := 0; i < 1000; i++ {
		sweep()
	}

	type sample struct {
		ns    int64
		index int
	}
	times := make([]int64, b.N)
	worst := make([]sample, b.N)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		start := time.Now()
		sweep()
		ns := time.Since(start).Nanoseconds()
		times[i] = ns
		worst[i] = sample{ns: ns, index: i}
	}
	b.StopTimer()

	sortedTimes := append([]int64(nil), times...)
	sort.Slice(sortedTimes, func(i, j int) bool { return sortedTimes[i] < sortedTimes[j] })
	sort.Slice(worst, func(i, j int) bool { return worst[i].ns > worst[j].ns })

	var sum int64
	for _, ns := range times {
		sum += ns
	}

	nodeSize := reflect.TypeOf(node[string]{}).Size()
	var mem uint64
	it := r.root.iterator()
	for {
		_, ok := it.next()
		if !ok {
			break
		}
		mem += uint64(nodeSize)
	}

	if b.N == 100000 {
		n := len(sortedTimes)
		fmt.Printf("Compare Routers/dux (%d routes, %d paths/sweep, %d samples)\n",
			len(benchPatternRoutes), len(benchMatchPaths), n)
		fmt.Printf("  mean:   %d ns\n", sum/int64(n))
		fmt.Printf("  median: %d ns\n", sortedTimes[n/2])
		fmt.Printf("  min:    %d ns\n", sortedTimes[0])
		fmt.Printf("  max:    %d ns\n", sortedTimes[n-1])
		fmt.Printf("  p90:    %d ns\n", sortedTimes[n*90/100])
		fmt.Printf("  p99:    %d ns\n", sortedTimes[n*99/100])
		fmt.Printf("  mem:    %d\n", mem)
		fmt.Printf("  worst:\n")
		for i := 0; i < 10 && i < len(worst); i++ {
			fmt.Printf("    %d: %d ns, index: %d\n", i+1, worst[i].ns, worst[i].index)
		}
	}
}
