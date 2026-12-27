package fastresearch

import (
	"context"
	"log/slog"

	"github.com/gonotelm-lab/gonotelm/internal/core/valobj"
	"github.com/gonotelm-lab/gonotelm/internal/domain/sourcesearch/entity"
	"github.com/gonotelm-lab/gonotelm/internal/port"

	pkgerr "github.com/gonotelm-lab/gonotelm/pkg/errors"
	"github.com/gonotelm-lab/gonotelm/pkg/slices"
)

type FastResearcher struct {
	webSearcher port.WebSearcher
}

func New(webSearcher port.WebSearcher) *FastResearcher {
	return &FastResearcher{
		webSearcher: webSearcher,
	}
}

type SearchQuery struct {
	NotebookId valobj.Id
	Query      string
	SourceType entity.SourceType
	Count      int
}

type SearchItem struct {
	Url     string
	Title   string
	Content string
}

type SearchResult struct {
	Items []*SearchItem
}

func (f *FastResearcher) Search(ctx context.Context, q *SearchQuery) (*SearchResult, error) {
	if f.webSearcher == nil {
		return nil, pkgerr.ErrInner.Msg("no websearcher configured")
	}

	resp, err := f.webSearcher.FastSearch(ctx, &port.WebSearchQuery{
		Query: q.Query,
		Count: q.Count,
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
		}
	})

	return &SearchResult{Items: items}, nil
}
