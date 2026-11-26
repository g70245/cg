package navigation

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestServerDirectory(t *testing.T) {
	for _, tt := range []struct{ title, want string }{
		{"Blue V.0615 [櫻之舞 V]", "1"},
		{"Blue [卡蓮 II]", "2"},
		{"Blue [獅子 I]", "3"},
		{"Blue [露比 IV]", "4"},
		{"[#] Blue [歌姬 III] [#]", "5"},
		{"Blue V.0615 [雙子座 II]", "6"},
		{"[#] Blue [雙子座 I] [#]", "6"},
		{"Blue [雙子座]", "6"},
		{"", ""}, {"Blue [未知 I]", ""},
		{"角色名雙子座", ""}, {"Blue [雙子座假名 II]", ""},
		{"Blue [雙子座 II] [露比 I]", ""},
	} {
		t.Run(tt.title, func(t *testing.T) {
			got, err := ServerDirectory(tt.title)
			if got != tt.want || (tt.want == "" && !errors.Is(err, ErrUnsupportedServer)) || (tt.want != "" && err != nil) {
				t.Fatalf("ServerDirectory(%q) = %q, %v; want %q", tt.title, got, err, tt.want)
			}
		})
	}
}

func writeResolverFixture(t *testing.T, root string, parts ...string) string {
	t.Helper()
	path := filepath.Join(append([]string{root, "map"}, parts...)...)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, testMapData(1, 1, nil), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestResolverSeparatesServersAndRoots(t *testing.T) {
	root := t.TempDir()
	resolver := new(PathResolver)
	for _, server := range []string{"1", "2", "3", "4", "5", "6"} {
		writeResolverFixture(t, root, "1", server, "2915.dat")
	}
	for _, server := range []string{"6", "4", "5", "1", "2", "3", "6"} {
		got, err := resolver.Resolve(root, server, 2915)
		want := filepath.Join(root, "map", "1", server, "2915.dat")
		if err != nil || got != want {
			t.Fatalf("server %s: %q, %v; want %q", server, got, err, want)
		}
	}
	other := t.TempDir()
	want := writeResolverFixture(t, other, "1", "6", "2915.dat")
	if got, err := resolver.Resolve(other, "6", 2915); err != nil || got != want {
		t.Fatalf("changed root: %q, %v", got, err)
	}
}

func TestResolverDoesNotFallBackToAnotherServer(t *testing.T) {
	root := t.TempDir()
	writeResolverFixture(t, root, "1", "4", "2915.dat")
	resolver := new(PathResolver)
	if _, err := resolver.Resolve(root, "6", 2915); err == nil {
		t.Fatal("used another server's map")
	}
	path := writeResolverFixture(t, root, "1", "6", "2915.dat")
	if _, err := resolver.Resolve(root, "6", 2915); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if _, err := resolver.Resolve(root, "6", 2915); err == nil {
		t.Fatal("missing cached map fell back to another server")
	}
	for _, server := range []string{"", "7", "../4"} {
		if _, err := resolver.Resolve(root, server, 2915); !errors.Is(err, ErrUnsupportedServer) {
			t.Fatalf("server %q: %v", server, err)
		}
	}
}

func TestResolverRetainsCommonMaps(t *testing.T) {
	for _, parts := range [][]string{{"1401.dat"}, {"0", "1401.dat"}} {
		root := t.TempDir()
		want := writeResolverFixture(t, root, parts...)
		if got, err := new(PathResolver).Resolve(root, "6", 1401); err != nil || got != want {
			t.Fatalf("common map: %q, %v", got, err)
		}
		if IsMazePath(root, want) {
			t.Fatal("common map classified as maze")
		}
	}
}
