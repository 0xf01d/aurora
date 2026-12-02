// Package toolsnamespace keeps caller-supplied tool names from colliding with
// the tool names the ChatGPT web product already exposes to the model.
//
// The chat UI hands the model its own tools — `read`, `glob`, `grep`, `write`,
// `shell`, `web_search` and friends. When a client offers a tool under one of
// those names, the model treats the *native* one as meant and either refuses
// ("the file-reading tool isn't responding") or silently answers from its own
// sandbox. Prefixing every caller tool before it reaches the prompt and
// stripping the prefix on the way back keeps the two namespaces apart while the
// client still sees exactly the names it sent.
package toolsnamespace

import "strings"

// Prefix marks a tool as caller-supplied. It is deliberately not a legal
// prefix of any native tool name.
const Prefix = "ext_"

// Out rewrites a caller tool name for the upstream prompt. Names already
// carrying the prefix are left alone so a second pass is harmless.
func Out(name string) string {
	if name == "" || strings.HasPrefix(name, Prefix) {
		return name
	}
	return Prefix + name
}

// In undoes Out. Anything without the prefix is returned untouched, so native
// names that leaked into a response cannot be mangled.
func In(name string) string {
	return strings.TrimPrefix(name, Prefix)
}
