package cache

import (
	"context"
	"testing"
)

// Flush empties one database under the prefix and leaves the other alone:
// what the tests that read Redis behind the server's back rely on.
func TestLiveKeyNamesAndFlush(t *testing.T) {
	r := liveRedis(t)
	ctx := context.Background()

	r.Cache.Set(ctx, Languages, "all", []string{"en"})
	r.Sessions.Set(ctx, Admins, "ada", map[string]string{"username": "ada"})

	if names, err := r.Cache.KeyNames(ctx, "languages:v0:all"); err != nil || len(names) != 1 {
		t.Fatalf("key names = %v, %v; want the languages' one value", names, err)
	}

	if err := r.Cache.Flush(ctx); err != nil {
		t.Fatal(err)
	}
	var all []string
	if r.Cache.Get(ctx, Languages, "all", &all) {
		t.Error("a flushed cache still answered")
	}
	var admin map[string]string
	if !r.Sessions.Get(ctx, Admins, "ada", &admin) {
		t.Error("flushing the cache database removed what the session database holds")
	}
}
