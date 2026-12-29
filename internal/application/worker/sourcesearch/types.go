package sourcesearch

import (
	"github.com/cloudwego/eino/components/model"
	"github.com/gonotelm-lab/gonotelm/internal/port"
)

type Deps struct {
	WebSearcher port.WebSearcher
	ChatModel   model.ToolCallingChatModel
}
