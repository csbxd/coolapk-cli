//go:build live

package coolapk_test

import (
	"context"
	"testing"
	"time"

	coolapk "github.com/csbxd/coolapk-cli/coolapkapi"
)

func TestLiveFetchCDID(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	id, err := coolapk.FetchCDID(ctx, coolapk.Session{})
	t.Logf("FetchCDID guest session: id=%q err=%v", id, err)
	if err != nil {
		t.Fatalf("FetchCDID failed: %v", err)
	}
	if id == "" {
		t.Fatal("empty CDID")
	}
}
