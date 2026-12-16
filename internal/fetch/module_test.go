package fetch

import (
	"os"
	"testing"
)

// requireNetwork skips the test when network access is unavailable (e.g. Nix sandbox).
func requireNetwork(t *testing.T) {
	t.Helper()
	if os.Getenv("GOPROXY") == "off" {
		t.Skip("skipping: requires network (GOPROXY=off)")
	}
}

func TestGetModuleInfoFromGoList(t *testing.T) {
	tests := []struct {
		name        string
		modulePath  string
		version     string
		wantOrigin  bool
		wantRef     string
		wantHash    string
		wantVCS     string
		wantURL     string
		needNetwork bool
	}{
		{
			name:       "pseudo-version extracts git hash",
			modulePath: "github.com/example/repo",
			version:    "v0.0.0-20231201120000-abcdef123456",
			wantOrigin: true,
			wantHash:   "abcdef123456",
			wantVCS:    "git",
			wantURL:    "https://github.com/example/repo",
		},
		{
			name:       "tagged version creates ref",
			modulePath: "github.com/example/repo",
			version:    "v1.2.3",
			wantOrigin: true,
			wantRef:    "refs/tags/v1.2.3",
			wantVCS:    "git",
			wantURL:    "https://github.com/example/repo",
		},
		{
			name:        "non-github module returns real origin from go list",
			modulePath:  "golang.org/x/mod",
			version:     "v0.32.0",
			wantOrigin:  true,
			wantVCS:     "git",
			wantURL:     "https://go.googlesource.com/mod",
			needNetwork: true,
		},
		{
			name:       "github submodule creates origin with subpath prefix",
			modulePath: "github.com/example/repo/subpkg",
			version:    "v1.0.0",
			wantOrigin: true,
			wantRef:    "refs/tags/subpkg/v1.0.0",
			wantVCS:    "git",
			wantURL:    "https://github.com/example/repo",
		},
		{
			name:       "github major version suffix is not a subdir",
			modulePath: "github.com/example/repo/v3",
			version:    "v3.47.0",
			wantOrigin: true,
			wantRef:    "refs/tags/v3.47.0",
			wantVCS:    "git",
			wantURL:    "https://github.com/example/repo",
		},
		{
			name:       "github submodule with major version suffix",
			modulePath: "github.com/example/repo/api/v2",
			version:    "v2.5.0",
			wantOrigin: true,
			wantRef:    "refs/tags/api/v2.5.0",
			wantVCS:    "git",
			wantURL:    "https://github.com/example/repo",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.needNetwork {
				requireNetwork(t)
			}

			f := &Fetcher{}
			info, err := f.getModuleInfoFromGoList(tt.modulePath, tt.version)
			if err != nil {
				t.Fatalf("getModuleInfoFromGoList() error = %v", err)
			}

			if info.Version != tt.version {
				t.Errorf("Version = %v, want %v", info.Version, tt.version)
			}

			if tt.wantOrigin {
				if info.Origin == nil {
					t.Fatal("Origin is nil, want non-nil")
				}
				if info.Origin.VCS != tt.wantVCS {
					t.Errorf("Origin.VCS = %v, want %v", info.Origin.VCS, tt.wantVCS)
				}
				if info.Origin.URL != tt.wantURL {
					t.Errorf("Origin.URL = %v, want %v", info.Origin.URL, tt.wantURL)
				}
				if tt.wantRef != "" && info.Origin.Ref != tt.wantRef {
					t.Errorf("Origin.Ref = %v, want %v", info.Origin.Ref, tt.wantRef)
				}
				if tt.wantHash != "" && info.Origin.Hash != tt.wantHash {
					t.Errorf("Origin.Hash = %v, want %v", info.Origin.Hash, tt.wantHash)
				}
			} else {
				if info.Origin != nil {
					t.Error("Origin is non-nil, want nil")
				}
			}
		})
	}
}

func TestGetModuleInfoManual(t *testing.T) {
	tests := []struct {
		name       string
		modulePath string
		version    string
		wantRef    string
		wantHash   string
		wantURL    string
	}{
		{
			name:       "v0.0.0 pseudo-version pins commit",
			modulePath: "github.com/example/repo",
			version:    "v0.0.0-20231201120000-abcdef123456",
			wantHash:   "abcdef123456",
			wantURL:    "https://github.com/example/repo/archive/abcdef123456.zip",
		},
		{
			name:       "pseudo-version after a release tag pins commit",
			modulePath: "github.com/example/repo",
			version:    "v1.1.2-0.20260921192925-7fe10db55c01",
			wantHash:   "7fe10db55c01",
			wantURL:    "https://github.com/example/repo/archive/7fe10db55c01.zip",
		},
		{
			name:       "pseudo-version after a release tag with major suffix pins commit",
			modulePath: "github.com/example/repo/v3",
			version:    "v3.154.1-0.20261210215007-597f74500ea9",
			wantHash:   "597f74500ea9",
			wantURL:    "https://github.com/example/repo/archive/597f74500ea9.zip",
		},
		{
			name:       "pseudo-version after a pre-release tag pins commit",
			modulePath: "github.com/example/repo",
			version:    "v1.2.3-rc.1.0.20231201120000-abcdef123456",
			wantHash:   "abcdef123456",
			wantURL:    "https://github.com/example/repo/archive/abcdef123456.zip",
		},
		{
			name:       "incompatible pseudo-version pins commit",
			modulePath: "github.com/example/repo",
			version:    "v2.0.1-0.20231201120000-abcdef123456+incompatible",
			wantHash:   "abcdef123456",
			wantURL:    "https://github.com/example/repo/archive/abcdef123456.zip",
		},
		{
			name:       "pre-release tag is a tag",
			modulePath: "github.com/example/repo",
			version:    "v1.0.0-alpha.1",
			wantRef:    "refs/tags/v1.0.0-alpha.1",
			wantURL:    "https://github.com/example/repo/archive/refs/tags/v1.0.0-alpha.1.zip",
		},
		{
			name:       "release tag is a tag",
			modulePath: "github.com/example/repo",
			version:    "v1.2.3",
			wantRef:    "refs/tags/v1.2.3",
			wantURL:    "https://github.com/example/repo/archive/refs/tags/v1.2.3.zip",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &Fetcher{}
			info, err := f.getModuleInfoManual(tt.modulePath, tt.version)
			if err != nil {
				t.Fatalf("getModuleInfoManual() error = %v", err)
			}
			if info.Origin == nil {
				t.Fatal("Origin is nil, want non-nil")
			}
			if info.Origin.Ref != tt.wantRef {
				t.Errorf("Origin.Ref = %q, want %q", info.Origin.Ref, tt.wantRef)
			}
			if info.Origin.Hash != tt.wantHash {
				t.Errorf("Origin.Hash = %q, want %q", info.Origin.Hash, tt.wantHash)
			}
			if got := f.buildGitHubArchiveURL(info); got != tt.wantURL {
				t.Errorf("buildGitHubArchiveURL() = %q, want %q", got, tt.wantURL)
			}
		})
	}
}

func TestIsPrivate(t *testing.T) {
	tests := []struct {
		name       string
		private    string
		modulePath string
		want       bool
	}{
		{
			name:       "exact match",
			private:    "github.com/myorg/private",
			modulePath: "github.com/myorg/private",
			want:       true,
		},
		{
			name:       "wildcard match",
			private:    "github.com/myorg/*",
			modulePath: "github.com/myorg/private",
			want:       true,
		},
		{
			name:       "prefix match",
			private:    "github.com/myorg",
			modulePath: "github.com/myorg/private",
			want:       true,
		},
		{
			name:       "no match",
			private:    "github.com/myorg/*",
			modulePath: "github.com/other/public",
			want:       false,
		},
		{
			name:       "multiple patterns",
			private:    "github.com/myorg/*,gitlab.com/internal/*",
			modulePath: "gitlab.com/internal/project",
			want:       true,
		},
		{
			name:       "empty private",
			private:    "",
			modulePath: "github.com/myorg/private",
			want:       false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &Fetcher{Private: tt.private}
			got := f.isPrivate(tt.modulePath)
			if got != tt.want {
				t.Errorf("isPrivate(%q) = %v, want %v", tt.modulePath, got, tt.want)
			}
		})
	}
}

func TestMatchPattern(t *testing.T) {
	tests := []struct {
		pattern    string
		modulePath string
		want       bool
	}{
		{"github.com/myorg/*", "github.com/myorg/repo", true},
		{"github.com/myorg/*", "github.com/myorg", true},
		{"github.com/myorg/*", "github.com/other/repo", false},
		{"github.com/myorg*", "github.com/myorg", true},
		{"github.com/myorg*", "github.com/myorgtest", true},
		{"github.com/myorg", "github.com/myorg/repo", true},
		{"github.com/myorg", "github.com/myorg", true},
		{"github.com/myorg", "github.com/other", false},
	}

	for _, tt := range tests {
		t.Run(tt.pattern+" vs "+tt.modulePath, func(t *testing.T) {
			got := matchPattern(tt.pattern, tt.modulePath)
			if got != tt.want {
				t.Errorf("matchPattern(%q, %q) = %v, want %v", tt.pattern, tt.modulePath, got, tt.want)
			}
		})
	}
}

func TestExtractHost(t *testing.T) {
	tests := []struct {
		modulePath string
		want       string
	}{
		{"github.com/example/repo", "github.com"},
		{"golang.org/x/mod", "golang.org"},
		{"buf.build/gen/go/org/repo", "buf.build"},
		{"example.com", "example.com"},
	}

	for _, tt := range tests {
		t.Run(tt.modulePath, func(t *testing.T) {
			// Test through directURL which uses extractHost internally
			f := &Fetcher{}
			url := f.directURL(tt.modulePath, "v1.0.0")
			if !hasPrefix(url, "https://"+tt.want) {
				t.Errorf("directURL(%q) should use host %q, got %q", tt.modulePath, tt.want, url)
			}
		})
	}
}

func TestDirectURL(t *testing.T) {
	tests := []struct {
		name       string
		modulePath string
		version    string
		wantURL    string
	}{
		{
			name:       "github simple tag",
			modulePath: "github.com/example/repo",
			version:    "v1.2.3",
			wantURL:    "https://github.com/example/repo/archive/refs/tags/v1.2.3.zip",
		},
		{
			name:       "github with special chars",
			modulePath: "github.com/example/repo",
			version:    "v1.0.0-rc.1",
			wantURL:    "https://github.com/example/repo/archive/refs/tags/v1.0.0-rc.1.zip",
		},
		{
			name:       "BSR module",
			modulePath: "buf.build/gen/go/org/repo",
			version:    "v1.0.0",
			wantURL:    "https://buf.build/gen/go/buf.build/gen/go/org/repo/@v/v1.0.0.zip",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &Fetcher{Verbose: false}
			got := f.directURL(tt.modulePath, tt.version)
			if got != tt.wantURL {
				t.Errorf("directURL() = %q, want %q", got, tt.wantURL)
			}
		})
	}
}

func TestURLEscaping(t *testing.T) {
	tests := []struct {
		name       string
		modulePath string
		version    string
		wantInURL  string
	}{
		{
			name:       "lowercase path not escaped",
			modulePath: "github.com/example/repo",
			version:    "v1.0.0",
			wantInURL:  "github.com/example/repo",
		},
		{
			name:       "uppercase gets escaped",
			modulePath: "github.com/Example/Repo",
			version:    "v1.0.0",
			wantInURL:  "!example/!repo",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &Fetcher{Proxy: "https://proxy.golang.org"}
			url := f.getDownloadURL(tt.modulePath, tt.version)
			if !contains(url, tt.wantInURL) {
				t.Errorf("URL should contain escaped path %q, got %q", tt.wantInURL, url)
			}
		})
	}
}

func TestFullHashExtraction(t *testing.T) {
	requireNetwork(t)

	tests := []struct {
		name         string
		modulePath   string
		version      string
		wantFullHash bool
	}{
		{
			name:         "github pseudo-version gets full hash from go list",
			modulePath:   "github.com/sirupsen/logrus",
			version:      "v1.9.3",
			wantFullHash: true,
		},
		{
			name:         "github tagged version gets full hash from go list",
			modulePath:   "github.com/spf13/cobra",
			version:      "v1.8.0",
			wantFullHash: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &Fetcher{}
			info, err := f.getModuleInfoFromGoList(tt.modulePath, tt.version)
			if err != nil {
				t.Fatalf("getModuleInfoFromGoList() error = %v", err)
			}

			if tt.wantFullHash {
				if info.Origin == nil || info.Origin.Hash == "" {
					t.Fatalf("Expected full hash, got Origin=%v", info.Origin)
				}

				hashLen := len(info.Origin.Hash)
				if hashLen != 40 {
					t.Errorf("Hash length = %d, want 40 (full git commit hash). Got: %s", hashLen, info.Origin.Hash)
				}
			}
		})
	}
}

func TestModuleTagPrefix(t *testing.T) {
	tests := []struct {
		modulePath string
		want       string
	}{
		{"github.com/owner/repo", ""},
		{"github.com/owner/repo/v3", ""},
		{"github.com/owner/repo/v2", ""},
		{"github.com/owner/repo/v10", ""},
		{"github.com/owner/repo/subpkg", "subpkg"},
		{"github.com/owner/repo/api/v1alpha1", "api/v1alpha1"},
		{"github.com/owner/repo/api/v2", "api"},
		{"github.com/owner/repo/sub/module", "sub/module"},
		{"github.com/owner/repo/v1", "v1"},
		{"github.com/owner/repo/v0", "v0"},
	}

	for _, tt := range tests {
		t.Run(tt.modulePath, func(t *testing.T) {
			got := moduleTagPrefix(tt.modulePath)
			if got != tt.want {
				t.Errorf("moduleTagPrefix(%q) = %q, want %q", tt.modulePath, got, tt.want)
			}
		})
	}
}

func TestIsMajorVersionSuffix(t *testing.T) {
	tests := []struct {
		s    string
		want bool
	}{
		{"v2", true},
		{"v3", true},
		{"v10", true},
		{"v1", false},
		{"v0", false},
		{"v1alpha1", false},
		{"v2beta1", false},
		{"api", false},
		{"", false},
		{"v", false},
	}

	for _, tt := range tests {
		t.Run(tt.s, func(t *testing.T) {
			got := isMajorVersionSuffix(tt.s)
			if got != tt.want {
				t.Errorf("isMajorVersionSuffix(%q) = %v, want %v", tt.s, got, tt.want)
			}
		})
	}
}
