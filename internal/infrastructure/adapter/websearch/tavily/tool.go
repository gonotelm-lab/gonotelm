package tavily

import (
	"context"
	"fmt"

	pkstring "github.com/gonotelm-lab/gonotelm/pkg/string"

	"github.com/bytedance/sonic"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
	"github.com/cloudwego/eino/schema"
)

var tavilySearchToolParams *schema.ParamsOneOf

const WebSearchToolName = "WebSearch"

func init() {
	var err error
	tavilySearchToolParams, err = utils.GoStruct2ParamsOneOf[payload]()
	if err != nil {
		panic(err)
	}
}

// Tool 返回供 Agent 调用的 Tavily 搜索工具。
func (m *impl) Tool() tool.InvokableTool {
	return &tavilySearchTool{impl: m}
}

type tavilySearchTool struct {
	impl *impl
}

var _ tool.InvokableTool = &tavilySearchTool{}

func (t *tavilySearchTool) Info(ctx context.Context) (*schema.ToolInfo, error) {
	return &schema.ToolInfo{
		Name: WebSearchToolName,
		Desc: "Search the web for up-to-date information and return a list of results with url, title and content.\n\n" +
			"Usage:\n" +
			"- Provide a clear, specific query text.\n" +
			"- Use max_results to control the number of results (default 10).\n" +
			"- Use search_depth 'advanced' for a more thorough but slower search, or 'basic' for a quick search.",
		ParamsOneOf: tavilySearchToolParams,
	}, nil
}

type webSearchToolResultItem struct {
	Url     string `json:"url"`
	Title   string `json:"title"`
	Content string `json:"content"`
}

func (t *tavilySearchTool) InvokableRun(
	ctx context.Context,
	args string,
	opts ...tool.Option,
) (string, error) {
	var input payload
	err := sonic.Unmarshal(pkstring.AsBytes(args), &input)
	if err != nil {
		return "", fmt.Errorf("args input is not valid json: %w", err)
	}

	if input.MaxResults <= 0 {
		input.MaxResults = 10
	}
	if input.Topic == "" {
		input.Topic = "general"
	}
	if input.SearchDepth == "" {
		input.SearchDepth = "basic"
	}

	result, err := t.impl.doSearch(ctx, &input)
	if err != nil {
		return "", fmt.Errorf("web search failed: %w", err)
	}

	items := make([]webSearchToolResultItem, 0, len(result.Items))
	for _, item := range result.Items {
		items = append(items, webSearchToolResultItem{
			Url:     item.Url,
			Title:   item.Title,
			Content: item.Content,
		})
	}

	output, err := sonic.Marshal(items)
	if err != nil {
		return "", fmt.Errorf("marshal web search result failed: %w", err)
	}

	return string(output), nil
}
