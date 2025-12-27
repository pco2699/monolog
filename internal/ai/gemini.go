package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"monolog/internal/db"
	"os"

	"github.com/google/generative-ai-go/genai"
	"google.golang.org/api/option"
)

type Client struct {
	genaiClient *genai.Client
	modelName   string
}

func NewClient(ctx context.Context) (*Client, error) {
	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("GEMINI_API_KEY is not set")
	}

	client, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		return nil, err
	}

	return &Client{
		genaiClient: client,
		modelName:   "gemini-3-flash-preview",
	}, nil
}

func (c *Client) Close() {
	c.genaiClient.Close()
}

type MagicFillResult struct {
	BadThing  string `json:"bad_thing"`
	GoodThing string `json:"good_thing"`
	Tomorrow  string `json:"tomorrow"`
}

func (c *Client) MagicFill(ctx context.Context, audioData []byte, mimeType string) (*MagicFillResult, error) {
	model := c.genaiClient.GenerativeModel(c.modelName)
	model.ResponseMIMEType = "application/json"
	model.SystemInstruction = &genai.Content{
		Parts: []genai.Part{genai.Text("Transcribe and strictly categorize the user's speech into these three fields: bad_thing, good_thing, and tomorrow. Do not summarize; preserve the user's details. Return JSON.")},
	}

	resp, err := model.GenerateContent(ctx,
		genai.Blob{MIMEType: mimeType, Data: audioData},
	)
	if err != nil {
		return nil, err
	}

	if len(resp.Candidates) == 0 {
		return nil, fmt.Errorf("no candidates returned")
	}

	var result MagicFillResult
	part := resp.Candidates[0].Content.Parts[0]
	if text, ok := part.(genai.Text); ok {
		if err := json.Unmarshal([]byte(text), &result); err != nil {
			return nil, err
		}
	} else {
		return nil, fmt.Errorf("unexpected part type")
	}

	return &result, nil
}

type CommentResult struct {
	Comment string `json:"comment"`
}

func (c *Client) GenerateComment(ctx context.Context, entry db.Entry) (string, error) {
	model := c.genaiClient.GenerativeModel(c.modelName)
	model.ResponseMIMEType = "application/json"
	model.SystemInstruction = &genai.Content{
		Parts: []genai.Part{genai.Text("Read the user's Three-Line Diary. Provide a short, warm, and insightful comment that validates their feelings and encourages their tomorrow's goal. Return JSON with a 'comment' field.")},
	}

	prompt := fmt.Sprintf("Bad thing: %s\nGood thing: %s\nTomorrow: %s", entry.BadThing, entry.GoodThing, entry.Tomorrow)
	resp, err := model.GenerateContent(ctx, genai.Text(prompt))
	if err != nil {
		return "", err
	}

	if len(resp.Candidates) == 0 {
		return "", fmt.Errorf("no candidates returned")
	}

	var result CommentResult
	part := resp.Candidates[0].Content.Parts[0]
	if text, ok := part.(genai.Text); ok {
		if err := json.Unmarshal([]byte(text), &result); err != nil {
			return "", err
		}
	} else {
		return "", fmt.Errorf("unexpected part type")
	}

	return result.Comment, nil
}
