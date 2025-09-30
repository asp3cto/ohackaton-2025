package summarize

import (
	"context"
	"strconv"

	"github.com/sashabaranov/go-openai"
)

type Summarizer interface {
	Summarize(ctx context.Context, info []RatingInfo) (string, error)
}

type OpenAISummarizer struct {
	c *openai.Client
}

func NewOpenAIClient(apiKey string, baseURL string) *OpenAISummarizer {
	cfg := openai.DefaultConfig(apiKey)
	cfg.BaseURL = baseURL

	return &OpenAISummarizer{
		c: openai.NewClientWithConfig(cfg),
	}
}

type RatingInfo struct {
	FriendName string
	Rating     int
	Comment    string
}

func (c *OpenAISummarizer) Summarize(ctx context.Context, info []RatingInfo) (string, error) {
	prompt := "Ты ассистент, который предоставляет обобщенную информацию по отзывам друзей об отеле. Пожалуйста, предоставь краткое резюме на русском языке, выделяя ключевые моменты, имена друзей и общие впечатления."
	for _, r := range info {
		prompt += "\n\n"
		prompt += r.FriendName + " поставил отелю оценку " + strconv.Itoa(r.Rating) + " из 5 и оставил следующий комментарий: " + r.Comment
	}

	resp, err := c.c.CreateChatCompletion(
		ctx,
		openai.ChatCompletionRequest{
			Model: "deepseek-chat",
			Messages: []openai.ChatCompletionMessage{
				{
					Role:    openai.ChatMessageRoleUser,
					Content: prompt,
				},
			},
			MaxCompletionTokens: 500,
		},
	)
	if err != nil {
		return "", err
	}

	return resp.Choices[0].Message.Content, nil
}
