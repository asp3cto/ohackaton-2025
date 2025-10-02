package summarize

import (
	"context"
	"strconv"

	"github.com/sashabaranov/go-openai"
)

type Summarizer interface {
	SummarizeWithCache(ctx context.Context, hotelID int, friendIDs []int, info []RatingInfo) (string, error)
	Summarize(ctx context.Context, info []RatingInfo) (string, error)
}

type OpenAISummarizer struct {
	c     *openai.Client
	model string
	cache Cache
}

func NewOpenAIClient(apiKey string, baseURL string, model string) *OpenAISummarizer {
	cfg := openai.DefaultConfig(apiKey)
	cfg.BaseURL = baseURL

	return &OpenAISummarizer{
		c:     openai.NewClientWithConfig(cfg),
		model: model,
		cache: NewSummaryCache(),
	}
}

type RatingInfo struct {
	Rating  int
	Comment string
}

const maxTokens = 1024

func (c *OpenAISummarizer) SummarizeWithCache(
	ctx context.Context,
	hotelID int, friendIDs []int, info []RatingInfo,
) (string, error) {
	// Try to get from cache first
	if cached, ok := c.cache.Get(hotelID, friendIDs); ok {
		return cached, nil
	}

	// Cache miss, generate summary
	summary, err := c.Summarize(ctx, info)
	if err != nil {
		return "", err
	}

	// Store in cache
	c.cache.Set(hotelID, friendIDs, summary)

	return summary, nil
}

func (c *OpenAISummarizer) Summarize(ctx context.Context, info []RatingInfo) (string, error) {
	prompt := "Ты ассистент, который обобщает отзывы друзей об отеле. " +
		"Задача: написать ОДНО краткое предложение на русском языке, которое объединяет все отзывы. " +
		"Требования:\n" +
		"- Только plain text, без markdown, без форматирования\n" +
		"- Начинай с 'Друзья оценили' или 'Друзья отметили'\n" +
		"- Упоминай положительные стороны, затем отрицательные через 'но' или 'однако'\n" +
		"- Не указывай имена друзей\n" +
		"- Не используй кавычки, звездочки или другие символы разметки\n\n" +
		"Примеры хороших резюме:\n" +
		"- Друзья оценили уют, хороший сервис и вкусный завтрак, но отмечают нехватку разнообразия питания" +
		" и иногда медленное обслуживание, несмотря на отличный вид из окна и комфортные номера.\n" +
		"- Друзья отметили чистоту номеров и приветливый персонал, " +
		"однако жалуются на устаревший ремонт и слабый Wi-Fi.\n\n" +
		"Отзывы:\n"

	for _, r := range info {
		prompt += "Оценка: " + strconv.Itoa(r.Rating) + "/5,"
		prompt += " комментарий: " + r.Comment + "\n\n"
	}

	prompt += "Напиши одно предложение-резюме:"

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
