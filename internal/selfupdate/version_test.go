package selfupdate

import "testing"

func TestParseVersion(t *testing.T) {
	cases := []struct {
		raw     string
		want    semanticVersion
		wantErr bool
	}{
		{raw: "v0.1.0", want: semanticVersion{major: 0, minor: 1, patch: 0}},
		{raw: "0.1.0", want: semanticVersion{major: 0, minor: 1, patch: 0}},
		{raw: "v1.2.3-rc.1", want: semanticVersion{major: 1, minor: 2, patch: 3, pre: "rc.1"}},
		{raw: "v1.2.3+build.5", want: semanticVersion{major: 1, minor: 2, patch: 3}},
		{raw: "dev", wantErr: true},
		{raw: "unknown", wantErr: true},
		{raw: "1.2", wantErr: true},
	}
	for _, tc := range cases {
		got, err := ParseVersion(tc.raw)
		if (err != nil) != tc.wantErr {
			t.Fatalf("ParseVersion(%q) error=%v, wantErr=%v", tc.raw, err, tc.wantErr)
		}
		if err == nil && got != tc.want {
			t.Fatalf("ParseVersion(%q)=%+v, want %+v", tc.raw, got, tc.want)
		}
	}
}

func TestIsStable(t *testing.T) {
	for _, raw := range []string{"v0.1.0", "0.1.0", "v1.2.3+build.5"} {
		if !IsStable(raw) {
			t.Fatalf("%q 应视为稳定版本", raw)
		}
	}
	for _, raw := range []string{"v1.0.0-rc.1", "dev", "unknown", "v1.2"} {
		if IsStable(raw) {
			t.Fatalf("%q 不应视为稳定版本", raw)
		}
	}
}

func TestIsNewer(t *testing.T) {
	cases := []struct {
		latest  string
		current string
		want    bool
		wantErr bool
	}{
		{latest: "v0.1.0", current: "0.0.9", want: true},
		{latest: "0.1.0", current: "0.1.0", want: false},
		{latest: "v0.1.1", current: "0.1.0", want: true},
		{latest: "v1.0.0", current: "0.9.9", want: true},
		{latest: "v0.1.0", current: "dev", wantErr: true},
		{latest: "v1.0.0-rc.1", current: "0.9.0", wantErr: true},
	}
	for _, tc := range cases {
		got, err := IsNewer(tc.latest, tc.current)
		if (err != nil) != tc.wantErr {
			t.Fatalf("IsNewer(%q,%q) error=%v, wantErr=%v", tc.latest, tc.current, err, tc.wantErr)
		}
		if err == nil && got != tc.want {
			t.Fatalf("IsNewer(%q,%q)=%v, want %v", tc.latest, tc.current, got, tc.want)
		}
	}
}
