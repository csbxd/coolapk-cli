package conformance

import (
	"bufio"
	"os"
	"reflect"
	"strings"
	"testing"

	coolapk "github.com/csbxd/coolapk-cli/coolapkapi"
	"github.com/csbxd/coolapk-cli/coolapkapi/token"
)

// TestBinarySurfaceCoverage checks that every exported method and package
// function recovered from the original release binary's pclntab exists in
// this reimplementation. The manifest was generated from libnsgo.so
// (MyGoolApk v0.2.13); methods that were fully inlined in the original
// binary are covered by the app's test suite instead.
func TestBinarySurfaceCoverage(t *testing.T) {
	sections := map[string][]string{}
	current := ""
	f, err := os.Open("manifest.txt")
	if err != nil {
		t.Skip("manifest.txt not present")
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			current = line[1 : len(line)-1]
			continue
		}
		sections[current] = append(sections[current], line)
	}
	coolapkType := reflect.TypeOf(&coolapk.Coolapk{})
	for _, name := range sections["methods"] {
		if !isExported(name) {
			continue
		}
		if _, ok := coolapkType.MethodByName(name); !ok {
			t.Errorf("missing *Coolapk method %s (present in original binary)", name)
		}
	}
	// Package-level symbols (compile-time check via direct references).
	_ = coolapk.FetchCDID
	_ = coolapk.UploadToOSSWithCtx
	_ = coolapk.Session{}
	_ = coolapk.WithUrgent
	_ = coolapk.DefaultAIModel
	_ = coolapk.LoginURL
	_ = coolapk.HomeTabFollowURL
	_ = coolapk.HomeTabFollowFeedURL
	_ = coolapk.HomeTabRankURL
	_ = coolapk.TopicTagListURL
	_ = coolapk.UserPicturesPageURL
	_ = coolapk.UserReviewsPageURL
	_ = coolapk.UserSecondhandPageURL
	_ = coolapk.New
	deviceType := reflect.TypeOf(token.Device{})
	for _, name := range sections["token"] {
		if _, ok := deviceType.MethodByName(name); !ok {
			t.Errorf("missing token.Device method %s", name)
		}
	}
	_ = token.NewMockDevice
	_ = token.GetDevice
	_ = token.GetToken
	_ = token.AppVersion
	_ = token.AppCode
}

func isExported(name string) bool {
	return name != "" && name[0] >= 'A' && name[0] <= 'Z'
}
