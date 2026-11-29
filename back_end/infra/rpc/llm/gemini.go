package llm

import (
	"context"
	"errors"
	"os"
	"sync"

	localCtx "github.com/glstr/futty_golang/back_end/infra/context"
	"google.golang.org/genai"
)

var (
	ErrReqAPIFailed = errors.New("request api failed")
)

const (
	geminiModelNameGemini25Flash     = "gemini-2.5-flash"
	geminiModelNameGemini3ProPreview = "gemini-3-pro-preview"
)

func InitGeminiClient(logBuffer *localCtx.LogBuffer) {
	defaultGeminiClient.init(logBuffer)
}

type GeminiClient interface {
	Generate(logBuffer *localCtx.LogBuffer, message string) (string, error)
}

var defaultGeminiClient = &geminiClient{}

func GetGeminiClient() GeminiClient {
	return defaultGeminiClient
}

type geminiClient struct {
	client *genai.Client
	once   sync.Once
}

func (s *geminiClient) init(logBuffer *localCtx.LogBuffer) {
	s.once.Do(func() {
		apiKey := os.Getenv("GEMINI_API_KEY")
		if apiKey == "" {
			apiKey = "AIzaSyD9rPlJdLzpqysjTr_VG-w2BYGsczyY5ns"
		}

		config := &genai.ClientConfig{
			APIKey: apiKey,
		}
		c, err := genai.NewClient(context.Background(), config)
		if err != nil {
			logBuffer.WriteLog("init_client[failed] error_msg[%s]", err.Error())
			panic(err)
		}
		s.client = c
	})
}

func (s *geminiClient) Generate(logBuffer *localCtx.LogBuffer, message string) (string, error) {
	result, err := s.client.Models.GenerateContent(
		context.Background(),
		geminiModelNameGemini25Flash,
		genai.Text(message),
		nil,
	)
	if err != nil {
		logBuffer.WriteLog("request_api[failed] error_msg[%s]", err.Error())
		return "", ErrReqAPIFailed
	}

	return result.Text(), nil
}
