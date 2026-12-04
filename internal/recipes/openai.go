package recipes

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// ChatCompletionsURL is the OpenAI chat endpoint. Tests replace it.
var ChatCompletionsURL = "https://api.openai.com/v1/chat/completions"

// Settings is the model call configuration.
type Settings struct {
	APIKey string
	Model  string
}

// Resolve returns a model of gpt-4o when model is empty.
func Resolve(apiKey, model string) (Settings, error) {
	if apiKey == "" {
		return Settings{}, errors.New("OpenAI API key not configured. Set openai.apiKey in config.json or OPENAI_API_KEY environment variable.")
	}
	if model == "" {
		model = "gpt-4o"
	}
	return Settings{APIKey: apiKey, Model: model}, nil
}

// Image is one vision attachment.
type Image struct {
	MIME   string
	Base64 string
}

// Caller talks to the chat completions endpoint.
type Caller struct {
	HTTP     *http.Client
	URL      string
	Settings Settings
}

// Detected is one title from a multi-recipe page.
type Detected struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

// Detection is the detectOnly payload, plus OCR text when images were read.
type Detection struct {
	MultipleRecipes bool
	Recipes         []Detected
	ExtractedText   string
}

const (
	maxOCR    = 8192
	maxDetect = 1024
	maxSingle = 4096
	maxMulti  = 8192
	maxText   = 4096
)

// DetectImages OCRs the images and then detects recipes in that text.
func (c Caller) DetectImages(ctx context.Context, images []Image) (Detection, error) {
	text, err := c.chat(ctx, maxOCR, ocrSystem, imageContent(ocrUser, images))
	if err != nil {
		return Detection{}, err
	}
	d, err := c.DetectText(ctx, text)
	if err != nil {
		return Detection{}, err
	}
	d.ExtractedText = text
	return d, nil
}

// DetectText lists recipes in text. A JSON failure becomes one unknown title.
func (c Caller) DetectText(ctx context.Context, text string) (Detection, error) {
	content, err := c.chat(ctx, maxDetect, DetectionPrompt(), detectionUser(text))
	if err != nil {
		return Detection{}, err
	}
	return parseDetection(content), nil
}

// ParseImage extracts one recipe from one image.
func (c Caller) ParseImage(ctx context.Context, img Image, tags []string) (Parsed, error) {
	content, err := c.chat(ctx, maxSingle, SystemPrompt(tags), imageContent(singleImageUser, []Image{img}))
	if err != nil {
		return Parsed{}, err
	}
	return ParseOpenAIResponse(content)
}

// ParseImages extracts one recipe from several pages.
// A single image uses the single-image prompt and token limit.
func (c Caller) ParseImages(ctx context.Context, images []Image, tags []string) (Parsed, error) {
	if len(images) == 0 {
		return Parsed{}, errors.New("No images provided")
	}
	if len(images) == 1 {
		return c.ParseImage(ctx, images[0], tags)
	}
	content, err := c.chat(ctx, maxMulti, MultiImageSystemPrompt(tags, len(images)), imageContent(multiImageUser(len(images)), images))
	if err != nil {
		return Parsed{}, err
	}
	return ParseOpenAIResponse(content)
}

// ParseText extracts a recipe from text, optionally one titled target.
func (c Caller) ParseText(ctx context.Context, text string, tags []string, target string) (Parsed, error) {
	content, err := c.chat(ctx, maxText, TargetedPrompt(tags, target), textUser(text))
	if err != nil {
		return Parsed{}, err
	}
	return ParseOpenAIResponse(content)
}

type chatRequest struct {
	Model       string        `json:"model"`
	Messages    []chatMessage `json:"messages"`
	MaxTokens   int           `json:"max_tokens"`
	Temperature float64       `json:"temperature"`
}

type chatMessage struct {
	Role    string `json:"role"`
	Content any    `json:"content"`
}

type textPart struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type imagePart struct {
	Type     string   `json:"type"`
	ImageURL imageURL `json:"image_url"`
}

type imageURL struct {
	URL    string `json:"url"`
	Detail string `json:"detail"`
}

func imageContent(intro string, images []Image) []any {
	parts := make([]any, 0, len(images)+1)
	parts = append(parts, textPart{Type: "text", Text: intro})
	for _, img := range images {
		parts = append(parts, imagePart{
			Type: "image_url",
			ImageURL: imageURL{
				URL:    "data:" + img.MIME + ";base64," + img.Base64,
				Detail: "high",
			},
		})
	}
	return parts
}

func (c Caller) chat(ctx context.Context, maxTokens int, system string, user any) (string, error) {
	if c.Settings.APIKey == "" {
		return "", errors.New("OpenAI API key not configured. Set openai.apiKey in config.json or OPENAI_API_KEY environment variable.")
	}
	model := c.Settings.Model
	if model == "" {
		model = "gpt-4o"
	}
	payload, err := marshalChat(chatRequest{
		Model: model,
		Messages: []chatMessage{
			{Role: "system", Content: system},
			{Role: "user", Content: user},
		},
		MaxTokens:   maxTokens,
		Temperature: 0.1,
	})
	if err != nil {
		return "", err
	}
	endpoint := c.URL
	if endpoint == "" {
		endpoint = ChatCompletionsURL
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.Settings.APIKey)
	client := c.HTTP
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return "", err
	}
	if resp.StatusCode != http.StatusOK {
		snippet := strings.TrimSpace(string(body))
		if len(snippet) > 300 {
			snippet = snippet[:300]
		}
		return "", fmt.Errorf("OpenAI API error: %s", snippet)
	}
	var parsed struct {
		Choices []struct {
			Message struct {
				Content *string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return "", err
	}
	if len(parsed.Choices) == 0 || parsed.Choices[0].Message.Content == nil || *parsed.Choices[0].Message.Content == "" {
		return "", errors.New("No response from OpenAI")
	}
	return *parsed.Choices[0].Message.Content, nil
}

func marshalChat(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

func parseDetection(content string) Detection {
	var parsed map[string]any
	if err := json.Unmarshal([]byte(stripFence(content)), &parsed); err != nil {
		return Detection{
			Recipes: []Detected{{Title: "Unknown Recipe", Description: "Could not detect recipe title"}},
		}
	}
	raw, _ := parsed["recipes"].([]any)
	recipes := make([]Detected, 0, len(raw))
	for _, item := range raw {
		obj, ok := item.(map[string]any)
		if !ok {
			continue
		}
		title := strings.TrimSpace(jsCoerce(obj["title"]))
		if title == "" {
			continue
		}
		recipes = append(recipes, Detected{
			Title:       title,
			Description: strings.TrimSpace(jsCoerce(obj["description"])),
		})
	}
	return Detection{MultipleRecipes: len(recipes) > 1, Recipes: recipes}
}

func jsCoerce(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	case bool:
		if !t {
			return ""
		}
		return "true"
	case float64:
		if t == 0 {
			return ""
		}
		if t == float64(int64(t)) {
			return fmt.Sprintf("%d", int64(t))
		}
		return fmt.Sprint(t)
	default:
		return fmt.Sprint(t)
	}
}
