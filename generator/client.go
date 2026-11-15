package generator

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"storygenerator/schema"

	"github.com/google/generative-ai-go/genai"
	"google.golang.org/api/option"
)

// GenerateStory executes the prompt using the Gemini API and returns the strongly-typed Story struct.
func GenerateStory(ctx context.Context, params StoryParams) (*schema.Story, error) {
	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("GEMINI_API_KEY environment variable is not set")
	}

	client, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		return nil, fmt.Errorf("failed to create GenAI client: %w", err)
	}
	defer client.Close()

	// Use the flash model which is optimal for speed and JSON generation
	model := client.GenerativeModel("gemini-2.5-flash")

	// iter := client.ListModels(ctx)
	// for {
	// 	m, err := iter.Next()
	// 	if err == iterator.Done {
	// 		break
	// 	}
	// 	if err != nil {
	// 		log.Fatal(err)
	// 	}
	// 	fmt.Println(m.Name)
	// }

	// Apply the system instructions
	model.SystemInstruction = &genai.Content{
		Parts: []genai.Part{genai.Text(SystemPrompt)},
	}

	// Construct the schema directly using genai types
	genSchema := genai.Schema{
		Type: genai.TypeObject,
		Properties: map[string]*genai.Schema{
			"title": {
				Type:        genai.TypeString,
				Description: "The engaging title of the story.",
			},
			"character_design": {
				Type:        genai.TypeString,
				Description: "An overarching 'Character Design' prompt to be used as a seed or reference for the image generator. Describes the main characters visually.",
			},
			"pages": {
				Type:        genai.TypeArray,
				Description: "The sequential pages of the story. Automatically scales for different story lengths (e.g., 10 to 15 pages).",
				Items: &genai.Schema{
					Type: genai.TypeObject,
					Properties: map[string]*genai.Schema{
						"page_number": {
							Type:        genai.TypeInteger,
							Description: "The sequential page number starting from 1.",
						},
						"narrative_text": {
							Type:        genai.TypeString,
							Description: "The narrative text for the page, appropriately paced for a picture book (e.g., 1-3 sentences).",
						},
						"image_prompt": {
							Type:        genai.TypeString,
							Description: "Highly descriptive image generation prompt to ensure visual continuity. Must include character references and consistent art style keywords.",
						},
					},
					Required: []string{"page_number", "narrative_text", "image_prompt"},
				},
			},
		},
		Required: []string{"title", "character_design", "pages"},
	}

	// Enforce the schema
	model.ResponseMIMEType = "application/json"
	model.ResponseSchema = &genSchema

	// Build the user prompt
	userPrompt, err := BuildUserPrompt(params)
	if err != nil {
		return nil, fmt.Errorf("failed to build user prompt: %w", err)
	}

	// Execute the request
	resp, err := model.GenerateContent(ctx, genai.Text(userPrompt))
	if err != nil {
		return nil, fmt.Errorf("failed to generate content: %w", err)
	}

	if len(resp.Candidates) == 0 || len(resp.Candidates[0].Content.Parts) == 0 {
		return nil, fmt.Errorf("gemini returned an empty response")
	}

	// Extract the text part of the response
	part := resp.Candidates[0].Content.Parts[0]
	textResponse, ok := part.(genai.Text)
	if !ok {
		return nil, fmt.Errorf("expected text response from gemini, got %T", part)
	}

	// Unmarshal the structured JSON string into our Go struct
	var generatedStory schema.Story
	if err := json.Unmarshal([]byte(textResponse), &generatedStory); err != nil {
		return nil, fmt.Errorf("failed to parse returned JSON into Story struct: %w. Raw response: %s", err, textResponse)
	}

	return &generatedStory, nil
}
