//go:build !windows

package main

import "strconv"

// Non-Windows shims for symbols that are defined only in *_windows.go files
// but referenced from platform-independent files. Windows builds never see
// this file, so Windows behaviour is untouched.
//
// These are deliberately no-ops / identity functions, not reimplementations:
// the Windows-only host integration (adapter DNS guard, firewall rule,
// registry proxy, native GUI strings) has no equivalent here. The CLI/TUI
// and the mihomo core still run; callers that only log or guard on these
// symbols keep working, and the limitations are stated in the release notes.

// itoa formats an int64 the way the Windows GUI helpers do.
func itoa(v int64) string { return strconv.FormatInt(v, 10) }

// tr is the identity translation off Windows: Chinese is the source
// language and the English table lives in the Windows GUI file.
func tr(s string) string { return s }

// shortVersion mirrors the Windows definition (see gui_dialogs_windows.go):
// "v" + version, or the dev label for untagged builds.
func shortVersion() string {
	if v := resolveVersion(); v != "dev" {
		return "v" + v
	}
	return tr("开发版")
}

// dnsGuardPath returns "" off Windows: there is no resolver-guard record
// file, and gui.go's diagnostics skip the dnsGuard line for "".
func dnsGuardPath() string { return "" }

// guardHostDNS is a no-op off Windows: pointing physical adapters at the
// tunnel's resolvers is a Windows registry/DNS-client operation.
func guardHostDNS(_ string) {}

// restoreHostDNS is a no-op off Windows for the same reason.
func restoreHostDNS() {}

// dnsGuardSummary reports that the guard does not exist on this platform.
func dnsGuardSummary() string { return "此平台不支持 DNS 守护" }
