package port

import "context"

type WebSearchQuery struct {
	Query string // query text
}

type WebSearchResultItem struct{}

type WebSearchResult struct {
	Items []*WebSearchResultItem
}

type WebSearcher interface {
	FastSearch(ctx context.Context, q *WebSearchQuery) (*WebSearchResult, error)
	DeepSearch(ctx context.Context, q *WebSearchQuery) (*WebSearchResult, error)
}

type DummyWebSearcher struct{}

func (*DummyWebSearcher) FastSearch(ctx context.Context, q *WebSearchQuery) (*WebSearchResult, error) {
	return &WebSearchResult{}, nil
}

func (*DummyWebSearcher) DeepSearch(ctx context.Context, q *WebSearchQuery) (*WebSearchResult, error) {
	return &WebSearchResult{}, nil
}
