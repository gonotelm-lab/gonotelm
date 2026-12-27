package port

import "context"

type WebSearchQuery struct {
	Query string // query text
	Count int
}

type WebSearchResultItem struct {
	Url     string
	Title   string
	Content string // optiontal
	Extras  map[string]any
}

type WebSearchResult struct {
	Items []*WebSearchResultItem
}

type WebSearcher interface {
	FastSearch(ctx context.Context, q *WebSearchQuery) (*WebSearchResult, error)
}

type DummyWebSearcher struct{}

func (*DummyWebSearcher) FastSearch(ctx context.Context, q *WebSearchQuery) (*WebSearchResult, error) {
	return &WebSearchResult{}, nil
}
