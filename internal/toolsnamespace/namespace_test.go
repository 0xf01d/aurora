package toolsnamespace

import "testing"

func TestOutPrefixesCallerNames(t *testing.T) {
	cases := map[string]string{
		"read":        "ext_read",
		"glob":        "ext_glob",
		"bash":        "ext_bash",
		"get_price":   "ext_get_price",
		"":            "",
		"ext_already": "ext_already",
	}
	for in, want := range cases {
		if got := Out(in); got != want {
			t.Errorf("Out(%q) = %q, want %q", in, got, want)
		}
	}
}

// The round trip is what the client experiences: it must get back exactly the
// name it sent, including a name that already looked prefixed.
func TestInUndoesOut(t *testing.T) {
	for _, name := range []string{"read", "glob", "bash", "get_price"} {
		if got := In(Out(name)); got != name {
			t.Errorf("In(Out(%q)) = %q", name, got)
		}
	}
}

// A native name must survive untouched: the model can reference its own tools
// in prose, and rewriting that would corrupt the answer.
func TestInLeavesNativeNamesAlone(t *testing.T) {
	for _, name := range []string{"read", "shell", "web_search", ""} {
		if got := In(name); got != name {
			t.Errorf("In(%q) = %q, want unchanged", name, got)
		}
	}
}
