package generator

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"time"

	"storygenerator/schema"
)

// GenerateImagesForStory creates an image for every page of the given story sequentially.
func GenerateImagesForStory(ctx context.Context, story *schema.Story, outputDir string) error {
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	fmt.Printf("Generating %d images sequentially using Pollinations.ai (Flux)...\n", len(story.Pages))

	for i := range story.Pages {
		page := &story.Pages[i]
		
		// Including strict negative prompts as per epic requirements
		fullPrompt := fmt.Sprintf("%s. %s. STRICT RULE: DO NOT INCLUDE any text, words, letters, speech bubbles, watermarks, signatures, or platform logos.", story.CharacterDesign, page.ImagePrompt)
		
		// Pollinations API endpoint
		encodedPrompt := url.PathEscape(fullPrompt)
		apiURL := fmt.Sprintf("https://image.pollinations.ai/prompt/%s?width=1280&height=720&model=flux&nologo=true", encodedPrompt)

		req, err := http.NewRequestWithContext(ctx, "GET", apiURL, nil)
		if err != nil {
			return fmt.Errorf("page %d: failed to create request: %w", page.PageNumber, err)
		}

		client := &http.Client{Timeout: 60 * time.Second}
		resp, err := client.Do(req)
		if err != nil {
			return fmt.Errorf("page %d: failed to fetch image: %w", page.PageNumber, err)
		}
		
		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			return fmt.Errorf("page %d: API returned status %s", page.PageNumber, resp.Status)
		}

		imgBytes, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			return fmt.Errorf("page %d: failed to read image response: %w", page.PageNumber, err)
		}
		
		if len(imgBytes) == 0 {
			return fmt.Errorf("page %d: generated image is empty", page.PageNumber)
		}

		fileName := fmt.Sprintf("page_%02d_%d.jpg", page.PageNumber, time.Now().Unix())
		filePath := filepath.Join(outputDir, fileName)

		if err := os.WriteFile(filePath, imgBytes, 0644); err != nil {
			return fmt.Errorf("page %d: failed to save image: %w", page.PageNumber, err)
		}

		page.ImageFile = filePath
		fmt.Printf("✅ Generated image for Page %d: %s\n", page.PageNumber, filePath)

		// Add a delay to avoid rate limiting
		if i < len(story.Pages)-1 {
			fmt.Println("Waiting 3 seconds before the next request...")
			time.Sleep(3 * time.Second)
		}
	}

	return nil
}
