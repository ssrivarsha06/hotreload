package filter_test

import (
	"testing"

	"github.com/ssrivarsha06/hotreload/internal/filter"
)

func TestFilter_ShouldWatchDir(t *testing.T) {
	f := filter.New()

	cases := []struct {
		path string
		want bool
	}{
		{"/project/pkg", true},
		{"/project/.git", false},
		{"/project/node_modules", false},
		{"/project/vendor", false},
		{"/project/.idea", false},
		{"/project/cmd/server", true},
	}

	for _, c := range cases {
		got := f.ShouldWatchDir(c.path)
		if got != c.want {
			t.Errorf("ShouldWatchDir(%q) = %v, want %v", c.path, got, c.want)
		}
	}
}

func TestFilter_ShouldTrigger(t *testing.T) {
	f := filter.New()

	cases := []struct {
		path string
		want bool
	}{
		{"/project/main.go", true},
		{"/project/internal/foo.go", true},
		{"/project/README.md", true},
		{"/project/.main.go.swp", false},
		{"/project/main.go~", false},
		{"/project/.DS_Store", false},
		{"/project/server.log", false},
		{"/project/server.o", false},
		{"/project/file.tmp", false},
	}

	for _, c := range cases {
		got := f.ShouldTrigger(c.path)
		if got != c.want {
			t.Errorf("ShouldTrigger(%q) = %v, want %v", c.path, got, c.want)
		}
	}
}
