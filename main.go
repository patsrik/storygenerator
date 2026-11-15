package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/joho/godotenv"

	"storygenerator/generator"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: Error loading .env file")
	}

	params := generator.StoryParams{
		ChildName: "Smaya",
		Age:       4,
		Gender:    "Female",
		Setting:   "A day in the swimming pool",
		Moral:     "Overcoming fear is good",
		ArtStyle:  "Watercolor illustration, soft pastel colors",
	}

	ctx := context.Background()

	fmt.Println("Generating story text...")
	story, err := generator.GenerateStory(ctx, params)
	if err != nil {
		log.Fatalf("Error generating story text: %v", err)
	}

	fmt.Println("Generating story images...")
	outputDir := "output_images"
	if err := generator.GenerateImagesForStory(ctx, story, outputDir); err != nil {
		log.Fatalf("Error generating story images: %v", err)
	}

	output, err := json.MarshalIndent(story, "", "  ")
	if err != nil {
		log.Fatalf("Error marshaling story: %v", err)
	}

	fmt.Println("Success! Here is the generated story:")
	fmt.Println(string(output))
}
