package mcpapi_test

import (
	"context"
	"encoding/json"
	"slices"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestPublishedToolInputSchemas(t *testing.T) {
	session, _ := connect(t)
	listed, err := session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(listed.Tools) == 0 {
		t.Fatal("no tools published")
	}
	for _, tool := range listed.Tools {
		raw, err := json.Marshal(tool.InputSchema)
		if err != nil {
			t.Fatal(err)
		}
		var schema any
		if err := json.Unmarshal(raw, &schema); err != nil {
			t.Fatal(err)
		}
		checkInputSchema(t, tool.Name, schema)
	}
}

func checkInputSchema(t *testing.T, path string, value any) {
	t.Helper()
	if _, ok := value.(bool); ok {
		return
	}
	schema, ok := value.(map[string]any)
	if !ok {
		t.Fatalf("%s: invalid schema %v", path, value)
	}
	typ, _ := schema["type"].(string)
	if !slices.Contains([]string{"object", "array", "string", "integer", "number", "boolean"}, typ) {
		t.Fatalf("%s: expected a concrete type: %v", path, schema)
	}
	if typ == "array" && schema["items"] == nil {
		t.Fatalf("%s: array has no items", path)
	}
	if properties, ok := schema["properties"].(map[string]any); ok {
		for name, property := range properties {
			checkInputSchema(t, path+"."+name, property)
		}
	}
	for _, keyword := range []string{"items", "additionalProperties"} {
		if child := schema[keyword]; child != nil {
			checkInputSchema(t, path+"."+keyword, child)
		}
	}
}

func TestOptionalToolInputsAndClearing(t *testing.T) {
	session, _ := connect(t)
	created := call[map[string]any](t, session, "create_issue", map[string]any{
		"team": "ENG", "title": "Optional input contract", "description": "Keep until cleared", "priority": 2, "estimate": 3, "labels": []string{"Bug"},
	})
	ref := created["identifier"].(string)
	updated := call[map[string]any](t, session, "update_issue", map[string]any{"issue": ref, "title": "Omitted fields stay unchanged"})
	if updated["description"] != "Keep until cleared" || updated["priority"] != "High" || updated["estimate"] != float64(3) || len(updated["labels"].([]any)) != 1 {
		t.Fatalf("omission changed fields: %v", updated)
	}
	cleared := call[map[string]any](t, session, "update_issue", map[string]any{
		"issue": ref, "description": "", "priority": 0, "estimate": "none", "labels": []string{},
	})
	if cleared["description"] != nil || cleared["estimate"] != nil || cleared["labels"] != nil || cleared["priority"] != "No priority" {
		t.Fatalf("explicit clearing failed: %v", cleared)
	}
	zero := call[map[string]any](t, session, "create_issue", map[string]any{"team": "ENG", "title": "Zero points", "estimate": 0})
	if zero["estimate"] != float64(0) || zero["priority"] != "No priority" {
		t.Fatalf("zero/default values lost: %v", zero)
	}
	for _, field := range []string{"estimate", "priority", "labels"} {
		result, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: "create_issue", Arguments: map[string]any{"team": "ENG", "title": "Reject null", field: nil}})
		if err != nil || !result.IsError {
			t.Fatalf("%s null accepted: %v, %v", field, result, err)
		}
	}
	call[map[string]any](t, session, "graphql", map[string]any{
		"query":     `mutation Clear($id: String!, $input: IssueUpdateInput!) { issueUpdate(id: $id, input: $input) { success } }`,
		"variables": map[string]any{"id": zero["id"], "input": map[string]any{"estimate": nil}},
	})
	got := call[map[string]any](t, session, "get_issue", map[string]any{"issue": zero["identifier"]})
	if got["estimate"] != nil {
		t.Fatalf("GraphQL null clearing failed: %v", got)
	}
}
