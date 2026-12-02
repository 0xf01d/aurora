package handler

import (
	"testing"

	officialtypes "aurora/typings/official"
)

func readTool() officialtypes.Tool {
	var t officialtypes.Tool
	t.Type = "function"
	t.Function.Name = "read"
	t.Function.Parameters = []byte(`{"type":"object","properties":{"filePath":{"type":"string"},"limit":{"type":"integer"}},"required":["filePath"]}`)
	return t
}

// The model calls ext_read with {"path": "b.py"}. Nothing rejects that here, so
// the call travels to a client that cannot execute it and the task dies with a
// 200. Measured in the tool log: it happened on the very first turn.
func TestInvalidToolArgumentsRejectsInventedParameter(t *testing.T) {
	calls := []officialtypes.ToolCall{{
		Function: officialtypes.ToolCallFunc{Name: "read", Arguments: `{"path":"b.py"}`},
	}}
	problem := invalidToolArguments(calls, []officialtypes.Tool{readTool()})
	if problem == "" {
		t.Fatal("invented parameter accepted")
	}
}

func TestInvalidToolArgumentsAcceptsCorrectCall(t *testing.T) {
	calls := []officialtypes.ToolCall{{
		Function: officialtypes.ToolCallFunc{Name: "read", Arguments: `{"filePath":"b.py"}`},
	}}
	if problem := invalidToolArguments(calls, []officialtypes.Tool{readTool()}); problem != "" {
		t.Fatalf("valid call rejected: %s", problem)
	}
}

// Optional parameters must not be demanded, and an unknown tool must not be
// judged here: only the client knows how to run it.
func TestInvalidToolArgumentsIsConservative(t *testing.T) {
	optional := []officialtypes.ToolCall{{
		Function: officialtypes.ToolCallFunc{Name: "read", Arguments: `{"filePath":"b.py","limit":5}`},
	}}
	if problem := invalidToolArguments(optional, []officialtypes.Tool{readTool()}); problem != "" {
		t.Fatalf("valid call with optional argument rejected: %s", problem)
	}
	unknown := []officialtypes.ToolCall{{
		Function: officialtypes.ToolCallFunc{Name: "ext_webfetch", Arguments: `{"anything":1}`},
	}}
	if problem := invalidToolArguments(unknown, []officialtypes.Tool{readTool()}); problem != "" {
		t.Fatalf("unknown tool judged here: %s", problem)
	}
	broken := []officialtypes.ToolCall{{
		Function: officialtypes.ToolCallFunc{Name: "read", Arguments: `not json`},
	}}
	if problem := invalidToolArguments(broken, []officialtypes.Tool{readTool()}); problem == "" {
		t.Fatal("non-object arguments accepted")
	}
}
