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
	c     *openai.Client
	model string
}

func NewOpenAIClient(apiKey string, baseURL string, model string) *OpenAISummarizer {
	cfg := openai.DefaultConfig(apiKey)
	cfg.BaseURL = baseURL

	return &OpenAISummarizer{
		c:     openai.NewClientWithConfig(cfg),
		model: model,
	}
}

type RatingInfo struct {
	FriendName string
	Rating     int
	Comment    string
}

const maxTokens = 1024

func (c *OpenAISummarizer) Summarize(ctx context.Context, info []RatingInfo) (string, error) {
	prompt := "Ты ассистент, который предоставляет обобщенную информацию по отзывам друзей об отеле. Пожалуйста," +
		"предоставь краткое резюме на русском языке, выделяя ключевые моменты, имена друзей и общие впечатления." +
		"Напиши одним предложением аккумулированный отзыв в plain text без указаний конкретных имен, например:" +
		"'Друзья оценили уют, но жалуются на питание'"
	for _, r := range info {
		prompt += "\n\n"
		prompt += r.FriendName +
			" поставил отелю оценку " +
			strconv.Itoa(r.Rating) + " из 5 и оставил следующий комментарий: " + r.Comment
	}

	resp, err := c.c.CreateChatCompletion(
		ctx,
		openai.ChatCompletionRequest{
			Model: c.model,
			Messages: []openai.ChatCompletionMessage{
				{
					Role:    openai.ChatMessageRoleUser,
					Content: prompt,
				},
			},
			MaxCompletionTokens: maxTokens,
		},
	)
	if err != nil {
		return "", err
	}

	return resp.Choices[0].Message.Content, nil
}
