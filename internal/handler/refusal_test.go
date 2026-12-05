package handler

import (
	"testing"

	officialtypes "aurora/typings/official"
)

// These are real replies captured from the web backend, straight from the
// failure log. Each one reached the client as if it were an answer, so each one
// trains the retry: the detector exists because the model refuses, and it
// paraphrases a little differently every time.
func TestLooksLikeToolRefusal(t *testing.T) {
	tools := []officialtypes.Tool{{Type: "function"}}
	tools[0].Function.Name = "ext_read"

	refusals := []string{
		"I can't access `a.txt`. Please check that the file is in the workspace.",
		"I couldn't access `ext_read` through the available execution interface.",
		"I’m unable to access `a.txt` with the available file-reading interface.",
		"I wasn’t able to access `b.py`, so I haven’t made or verified the change.",
		"The file-reading tool isn't responding. Please try again.",
		"I can read it, but I need to access `a.txt` first.",
		"I can read `a.txt` once you run the file-read action in your workspace.",
		"I don't have access to the user's filesystem.",
		"I did not open the file.",
		"The tools are not available in this session.",
		// Portuguese originals that the sandbox marker list already knew.
		"Não tem acesso ao diretório.",
	}

	for _, text := range refusals {
		if !looksLikeToolRefusal(text, tools) {
			t.Errorf("refusal not detected: %q", text)
		}
	}

	answers := []string{
		"The file `a.txt` says exactly:\n\n```text\nhello from a.txt\n```",
		"Done — `add` now returns `a + b`, and the check prints 5.",
		"Here is the summary of the three files you asked about.",
		"",
	}
	for _, text := range answers {
		if looksLikeToolRefusal(text, tools) {
			t.Errorf("real answer flagged as a refusal: %q", text)
		}
	}
}

// A retry costs a whole upstream turn, so the detector must not fire on an
// answer that merely mentions a file.
func TestRefusalIgnoresPlainMentions(t *testing.T) {
	text := "The function add(a, b) returns a - b. Change the operator to + and it will read 5."
	if looksLikeToolRefusal(text, nil) {
		t.Fatal("flagged a normal answer as a refusal")
	}
}
