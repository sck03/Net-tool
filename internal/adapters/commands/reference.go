package commands

import (
	"crypto/sha256"
	"fmt"
	"slices"
	"sync"
)

// Entry assists human operators. It never authorizes an automation command.
type Entry struct {
	ID       string `json:"id"`
	Category string `json:"category"`
	Title    string `json:"title"`
	Command  string `json:"command"`
	View     string `json:"view"`
	Scope    string `json:"scope"`
	Effect   string `json:"effect"`
	Notes    string `json:"notes"`
	Source   string `json:"source"`
	Evidence string `json:"evidence"`
}

type addReference func(category, title, command, view, scope, effect, notes, source, evidence string)

// Stable across ordering and unrelated additions; changing command/view changes its ID.
func referenceID(platform, category, command, view string) string {
	digest := sha256.Sum256([]byte(platform + "\x00" + category + "\x00" + command + "\x00" + view))
	return fmt.Sprintf("%s-%x", platform, digest[:8])
}

// Cache each immutable branch on first use; opening one vendor's reference
// should not build and retain every other vendor's entries.
var referenceCache = func() map[string]func() []Entry {
	out := make(map[string]func() []Entry, len(families))
	for _, family := range families {
		out[family.ID] = sync.OnceValue(func() []Entry { return buildReference(family.ID) })
	}
	return out
}()

func Reference(platform string) []Entry {
	if entries, ok := referenceCache[platform]; ok {
		return slices.Clone(entries())
	}
	return []Entry{}
}

func buildReference(platform string) []Entry {
	family, ok := Lookup(platform)
	if !ok {
		return []Entry{}
	}
	out := []Entry{}
	add := func(category, title, command, view, scope, effect, notes, source, evidence string) {
		entry := Entry{referenceID(platform, category, command, view), category, title, command, view, scope, effect, notes, source, evidence}
		// A reviewed recipe supersedes the generic query description. Keep the
		// recipe's existing identity and metadata, without showing it twice.
		if category != "查询" && effect == "read" {
			if i := slices.IndexFunc(out, func(e Entry) bool { return e.Category == "查询" && e.Command == command }); i >= 0 {
				out[i] = entry
				return
			}
		}
		out = append(out, entry)
	}
	for _, query := range Queries(platform) {
		add("查询", query, query, "用户/特权视图", family.Label, "read",
			"固定查询候选；需核对型号、Release、权限与产品能力。", "docs/command-catalog.md", "候选，未实机认证")
	}
	switch family.Vendor {
	case "h3c":
		h3cReference(platform, add)
	case "huawei":
		huaweiReference(platform, add)
	case "ruijie":
		ruijieReference(platform, add)
	}
	return out
}
