package evaluation

import (
	"context"
	"os"

	"github.com/HarukiGoda/zero-interview/backend/internal/application"
	"google.golang.org/genai"
)

const MODEL_NAME = "gemini-3.5-flash-lite"

func EvaluateWithExternalAPI(ctx context.Context, application *application.Application) (*Evaluation, error) {
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  os.Getenv("GEMINI_API_KEY"),
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		return nil, err
	}

	content := genai.Text(application.Resume)

	res, err := client.Models.GenerateContent(ctx, MODEL_NAME, content, &genai.GenerateContentConfig{})
	if err != nil {
		return nil, err
	}

	summary := res.Text()

	eval := &Evaluation{
		Summary: summary,
	}

	return eval, nil
}
