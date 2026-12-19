// SPDX-License-Identifier: GPL-3.0-only
//go:build windows

package dialogs

import "lumapod/windows/i18n"

// Windows runtime projects and references from THIRD-PARTY-NOTICES.md.
var openSourceProjects = [...]struct {
	name, url string
}{
	{"saundo", "https://github.com/4202217/saundo"},
	{"airplay2-sender-cpp", "https://github.com/akustikrausch/airplay2-sender-cpp"},
	{"pyatv", "https://github.com/postlund/pyatv"},
	{"AirFlash", "https://github.com/Ding-Kyoma/AirFlash"},
	{"now-playing-service", "https://github.com/Widdit/now-playing-service"},
	{"TaskbarLyrics", "https://github.com/ANYNC/TaskbarLyrics"},
	{"Go", "https://go.dev/"},
	{"hashicorp/mdns", "https://github.com/hashicorp/mdns"},
	{"miekg/dns", "https://github.com/miekg/dns"},
	{"golang.org/x/crypto", "https://pkg.go.dev/golang.org/x/crypto"},
	{"golang.org/x/image", "https://pkg.go.dev/golang.org/x/image"},
	{"golang.org/x/net", "https://pkg.go.dev/golang.org/x/net"},
	{"golang.org/x/sys", "https://pkg.go.dev/golang.org/x/sys"},
}

func openSourceProjectCredit(name string) i18n.OpenSourceCredit {
	if c, ok := i18n.T().OpenSourceCredits[name]; ok {
		return c
	}
	return i18n.OpenSourceCredit{}
}
