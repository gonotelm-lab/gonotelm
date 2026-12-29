package port

import (
	"context"

	"github.com/cloudwego/eino/components/tool"
)

type WebSearchDepth string

const (
	WebSearchDepthFast WebSearchDepth = "fast"
	WebSearchDepthDeep WebSearchDepth = "deep"
)

type WebSearchQuery struct {
	Query string // query text
	Count int
	Depth WebSearchDepth
}

type WebSearchResultItem struct {
	Url     string
	Title   string
	Content string // optional
	Summary string // optional
	Extras  map[string]any
}

type WebSearchResult struct {
	Items []*WebSearchResultItem
}

type webSearchOptions struct{}

type WebSearchOption struct {
	apply      func(*webSearchOptions)
	customImpl any
}

func GetWebSearchOption(opts ...WebSearchOption) *webSearchOptions {
	o := &webSearchOptions{}
	for _, opt := range opts {
		opt.apply(o)
	}

	return o
}

func WrapCustomWebSearchOption[T any](fn func(*T)) WebSearchOption {
	return WebSearchOption{
		customImpl: fn,
	}
}

func GetCustomWebSearchOption[T any](base *T, opts ...WebSearchOption) *T {
	if base == nil {
		base = new(T)
	}

	for _, opt := range opts {
		if wrap := opt.customImpl; wrap != nil {
			if wrapImpl, ok := wrap.(func(*T)); ok && wrapImpl != nil {
				wrapImpl(base)
			}
		}
	}

	return base
}

type WebSearcher interface {
	Search(ctx context.Context, q *WebSearchQuery, opts ...WebSearchOption) (*WebSearchResult, error)
	Tool() tool.InvokableTool
}

type DummyWebSearcher struct{}

func (*DummyWebSearcher) FastSearch(ctx context.Context, q *WebSearchQuery) (*WebSearchResult, error) {
	return &WebSearchResult{}, nil
}
