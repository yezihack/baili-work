package favorites

import "testing"

func TestParseRepoRef(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{"完整 URL 带末尾斜杠", "https://github.com/anefzaoui/misterdownloadmanager/", "anefzaoui/misterdownloadmanager", false},
		{"完整 URL 无末尾斜杠", "https://github.com/anefzaoui/misterdownloadmanager", "anefzaoui/misterdownloadmanager", false},
		{"http 协议", "http://github.com/owner/name", "owner/name", false},
		{"www 域名", "https://www.github.com/owner/name", "owner/name", false},
		{"裸域名无协议", "github.com/owner/name", "owner/name", false},
		{"裸 owner/name", "owner/name", "owner/name", false},
		{"带 .git 后缀", "https://github.com/owner/name.git", "owner/name", false},
		{"带查询串", "https://github.com/owner/name?tab=readme", "owner/name", false},
		{"带片段", "https://github.com/owner/name#readme", "owner/name", false},
		{"带子路径只取前两段", "https://github.com/owner/name/tree/main", "owner/name", false},
		{"首尾空白", "  owner/name  ", "owner/name", false},
		{"点连字符下划线", "some-org/my.repo_name", "some-org/my.repo_name", false},
		{"空串", "", "", true},
		{"仅空格", "   ", "", true},
		{"非 GitHub 域名", "https://gitlab.com/owner/name", "", true},
		{"非 GitHub 域名无协议", "gitlab.com/owner/name", "", true},
		{"不支持的协议", "ftp://github.com/owner/name", "", true},
		{"路径段不足", "https://github.com/owner", "", true},
		{"空 owner", "/name", "", true},
		{"空 name", "owner/", "", true},
		{"非法字符", "owner/n@me", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseRepoRef(tt.input)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ParseRepoRef(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("ParseRepoRef(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestRepoWebURL(t *testing.T) {
	tests := []struct{ repo, want string }{
		{"owner/name", "https://github.com/owner/name"},
		{"some-org/my.repo_name", "https://github.com/some-org/my.repo_name"},
	}
	for _, tt := range tests {
		if got := RepoWebURL(tt.repo); got != tt.want {
			t.Errorf("RepoWebURL(%q) = %q, want %q", tt.repo, got, tt.want)
		}
	}
}
