package generator

import (
	"bytes"
	"fmt"
	"text/template"
)

// StoryParams holds the variables required to generate the core story prompt.
type StoryParams struct {
	ChildName string
	Age       int
	Gender    string
	Setting   string
	Moral     string
	ArtStyle  string // Optional art style for the image prompts
}

// SystemPrompt defines the core instructions for the LLM.
const SystemPrompt = `You are an expert children's book author and illustrator director. 
Your goal is to write engaging, imaginative, and age-appropriate stories, and provide detailed prompts to generate the illustrations.
CRITICAL INSTRUCTIONS:
1. Pacing: The story must be appropriately paced for a picture book, containing EXACTLY 1 to 3 sentences per page.
2. Tone: The vocabulary and themes MUST be perfectly suited for the child's age.
3. Structure: You must return the output strictly adhering to the provided JSON Schema.

IMAGE GENERATION INSTRUCTIONS:
1. Character Design: You must create an overarching 'character_design' prompt. This should be a highly detailed physical description of the main character(s) (e.g., hair color, clothing, distinct features, art style) to act as a seed for visual consistency across all pages.
2. Page Prompts: For every single page, provide a highly descriptive 'image_prompt'. 
   - This prompt MUST explicitly reference the character design elements to ensure visual continuity.
   - It MUST describe the specific action and setting of that page.
   - It MUST include consistent art style keywords.`

// userPromptTemplate is the template into which we inject the specific variables.
const userPromptTemplate = `Please write a story based on the following parameters:

- Main Character's Name: {{.ChildName}}
- Age of the Target Reader: {{.Age}}
- Gender: {{.Gender}}
- Setting: {{.Setting}}
- Moral/Lesson to Learn: {{.Moral}}
{{- if .ArtStyle }}
- Desired Art Style: {{.ArtStyle}}
{{- end }}

Please ensure the story flows beautifully across the pages, subtly teaching the moral while keeping a {{.Age}}-year-old thoroughly entertained.`

// BuildUserPrompt takes the parameters and generates the exact string to send to the LLM.
func BuildUserPrompt(params StoryParams) (string, error) {
	tmpl, err := template.New("user_prompt").Parse(userPromptTemplate)
	if err != nil {
		return "", fmt.Errorf("failed to parse prompt template: %w", err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, params); err != nil {
		return "", fmt.Errorf("failed to execute prompt template: %w", err)
	}

	return buf.String(), nil
}
