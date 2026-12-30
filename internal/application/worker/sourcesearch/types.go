package sourcesearch

import (
	"github.com/gonotelm-lab/gonotelm/internal/infrastructure/llm/chat"
	"github.com/gonotelm-lab/gonotelm/internal/port"
)

type Deps struct {
	WebSearcher port.WebSearcher
	LLMGateway  *chat.Gateway
}
