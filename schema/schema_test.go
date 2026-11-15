package schema

import (
	"encoding/json"
	"testing"
)

func TestStorySchema(t *testing.T) {
	schemaStr := StorySchema()

	// Ensure the schema string is valid JSON
	var schemaMap map[string]interface{}
	err := json.Unmarshal([]byte(schemaStr), &schemaMap)
	if err != nil {
		t.Fatalf("Failed to parse generated schema JSON: %v", err)
	}

	// Verify top-level properties
	if schemaMap["type"] != "object" {
		t.Errorf("Expected root type to be 'object', got '%v'", schemaMap["type"])
	}

	req, ok := schemaMap["required"].([]interface{})
	if !ok || len(req) != 3 {
		t.Errorf("Expected 3 required root properties (title, character_design, pages), got %v", req)
	}

	props, ok := schemaMap["properties"].(map[string]interface{})
	if !ok {
		t.Fatalf("Expected properties object")
	}

	if _, hasTitle := props["title"]; !hasTitle {
		t.Error("Missing 'title' property in schema")
	}
	if _, hasPages := props["pages"]; !hasPages {
		t.Error("Missing 'pages' property in schema")
	}

	pagesProp := props["pages"].(map[string]interface{})
	if pagesProp["type"] != "array" {
		t.Errorf("Expected 'pages' type to be 'array', got '%v'", pagesProp["type"])
	}
}
