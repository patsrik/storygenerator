package generator

import (
	"strings"
	"testing"
)

func TestBuildUserPrompt(t *testing.T) {
	// Test Payload 1: 8-year-old boy learning focus
	params1 := StoryParams{
		ChildName: "Leo",
		Age:       8,
		Gender:    "Boy",
		Setting:   "A futuristic city with flying cars",
		Moral:     "The importance of focus and avoiding distractions",
		ArtStyle:  "Cyberpunk comic book style, vibrant neon colors",
	}

	prompt1, err := BuildUserPrompt(params1)
	if err != nil {
		t.Fatalf("Failed to build prompt 1: %v", err)
	}

	expectedStrings1 := []string{"Leo", "8", "Boy", "A futuristic city", "focus", "Cyberpunk comic book style"}
	for _, expected := range expectedStrings1 {
		if !strings.Contains(prompt1, expected) {
			t.Errorf("Prompt 1 is missing expected variable '%s'. Prompt:\n%s", expected, prompt1)
		}
	}

	// Test Payload 2: 3-year-old girl (No art style)
	params2 := StoryParams{
		ChildName: "Mia",
		Age:       3,
		Gender:    "Girl",
		Setting:   "A magical forest filled with friendly animals",
		Moral:     "Sharing toys with friends makes everyone happy",
	}

	prompt2, err := BuildUserPrompt(params2)
	if err != nil {
		t.Fatalf("Failed to build prompt 2: %v", err)
	}

	expectedStrings2 := []string{"Mia", "3", "Girl", "magical forest", "Sharing"}
	for _, expected := range expectedStrings2 {
		if !strings.Contains(prompt2, expected) {
			t.Errorf("Prompt 2 is missing expected variable '%s'. Prompt:\n%s", expected, prompt2)
		}
	}
}
