package fastresearch

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	einomodel "github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
	"github.com/gonotelm-lab/gonotelm/internal/conf"
	"github.com/gonotelm-lab/gonotelm/internal/core/valobj"
	"github.com/gonotelm-lab/gonotelm/internal/domain/sourcesearch/entity"
	llmchat "github.com/gonotelm-lab/gonotelm/internal/infrastructure/llm/chat"
	"github.com/gonotelm-lab/gonotelm/internal/port"

	"github.com/gonotelm-lab/gonotelm/pkg/agent/v2"
	pkgjson "github.com/gonotelm-lab/gonotelm/pkg/encoding/json"
	pkgerr "github.com/gonotelm-lab/gonotelm/pkg/errors"
	"github.com/gonotelm-lab/gonotelm/pkg/slices"
)

const (
	agentName     = "fast-researcher"
	agentMaxRound = 20
)

type FastResearcher struct {
	webSearcher port.WebSearcher
	llmGateway  *llmchat.Gateway
}

func New(webSearcher port.WebSearcher, llmGateway *llmchat.Gateway) *FastResearcher {
	return &FastResearcher{
		webSearcher: webSearcher,
		llmGateway:  llmGateway,
	}
}

type SearchQuery struct {
	NotebookId valobj.Id
	Query      string
	SourceType entity.SourceType
	Count      int
}

type SearchItem struct {
	Url     string `json:"url"`
	Title   string `json:"title"`
	Content string `json:"content"`
	Summary string `json:"summary"`
}

type SearchResult struct {
	Items []*SearchItem `json:"items"`
}

func (f *FastResearcher) Search(ctx context.Context, q *SearchQuery) (*SearchResult, error) {
	if f.webSearcher == nil {
		return nil, pkgerr.ErrInner.Msg("no websearcher configured")
	}

	if r, err := f.agentSearch(ctx, q); err == nil {
		return r, nil
	} else {
		slog.WarnContext(ctx, "agent fast research failed, fallback to naive search", slog.Any("err", err))
	}

	return f.naiveSearch(ctx, q)
}

func (f *FastResearcher) agentSearch(ctx context.Context, q *SearchQuery) (*SearchResult, error) {
	if f.llmGateway == nil {
		return nil, pkgerr.ErrInner.Msg("no llm gateway configured")
	}

	cfg := conf.WorkerGlobal().SourceSearch.FastResearch
	chatModel, err := f.llmGateway.GetChatModel(cfg.ModelProvider)
	if err != nil {
		return nil, pkgerr.WithMessagef(err, "get fast research chat model failed, notebook_id=%s", q.NotebookId)
	}

	maxRound := cfg.MaxRound
	if maxRound <= 0 {
		maxRound = agentMaxRound
	}

	var options []einomodel.Option
	if cfg.Model != "" {
		options = append(options, llmchat.WithModel(cfg.Model))
	}

	// 使用 Agent 进行快速 research
	runner, err := agent.NewStatelessRunner(ctx, agent.RunnerConfig{
		Name:     agentName,
		Model:    chatModel,
		Options:  options,
		MaxRound: maxRound,
		Verbose:  conf.WorkerGlobal().Worker.AgentVerbose,
		Tools:    []agent.Tool{f.webSearcher.Tool()},
	})
	if err != nil {
		return nil, pkgerr.WithMessagef(err, "create agent runner failed, notebook_id=%s", q.NotebookId)
	}

	session := agent.NewStatelessSession()
	session.Append(schema.UserMessage(buildFastResearchPrompt(q)))
	output, err := runner.Run(ctx, session, agent.StatelessRunConfig{})
	if err != nil {
		return nil, pkgerr.WithMessagef(err, "agent run failed, notebook_id=%s", q.NotebookId)
	}
	if output == nil || output.Final == nil {
		return nil, pkgerr.ErrInner.Msg("agent returned empty final message")
	}

	result, err := parseAgentSearchResult(output.Final.Content)
	if err != nil {
		return nil, pkgerr.WithMessagef(err, "parse agent search result failed")
	}

	return result, nil
}

func parseAgentSearchResult(content string) (*SearchResult, error) {
	var result SearchResult
	if err := pkgjson.Unmarshal([]byte(content), &result); err != nil {
		return nil, err
	}

	for _, item := range result.Items {
		if item == nil || strings.TrimSpace(item.Url) == "" {
			return nil, fmt.Errorf("search item url is required")
		}
	}

	return &result, nil
}

func (f *FastResearcher) naiveSearch(ctx context.Context, q *SearchQuery) (*SearchResult, error) {
	resp, err := f.webSearcher.Search(ctx, &port.WebSearchQuery{
		Query: q.Query,
		Count: q.Count,
		Depth: port.WebSearchDepthFast,
	})
	if err != nil {
		slog.ErrorContext(ctx, "web search failed", slog.Any("err", err))
		return nil, pkgerr.WithMessagef(err, "web search failed")
	}

	items := slices.Map(resp.Items, func(t *port.WebSearchResultItem) *SearchItem {
		return &SearchItem{
			Url:     t.Url,
			Title:   t.Title,
			Content: t.Content,
			Summary: t.Summary,
		}
	})

	return &SearchResult{Items: items}, nil
}
