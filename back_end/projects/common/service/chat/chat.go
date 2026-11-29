package chat

import (
	"errors"

	localCtx "github.com/glstr/futty_golang/back_end/infra/context"
	"github.com/glstr/futty_golang/back_end/infra/rpc/llm"
	"github.com/glstr/futty_golang/back_end/projects/common/service/svcerr"
)

var (
	ErrReqAPIFailed = errors.New("request api failed")
)

const (
	geminiServiceName = "gemini_service"
)

type ChatService interface {
	Chat(logBuffer *localCtx.LogBuffer, message string) (string, error)
}

var defaultGeminiService = new(GeminiService)
var chatServiceMap = map[string]ChatService{
	geminiServiceName: defaultGeminiService,
}

func GetChatService(service string) (ChatService, error) {
	if srv, find := chatServiceMap[service]; find {
		return srv, nil
	}
	return nil, svcerr.ErrNotFoundService
}

type GeminiService struct{}

func (s *GeminiService) Chat(logBuffer *localCtx.LogBuffer, message string) (string, error) {
	return llm.GetGeminiClient().Generate(logBuffer, message)
}
