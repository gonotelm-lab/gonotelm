package port

import (
	"context"
)

type Summarizer interface {
	Summarize(ctx context.Context, text string, opts ...SummarizeOption) (string, error)
}

type SummarizeOptionImpl struct {
	Provider string
	Prompt   string
	Model    string
	MinWord  int
	MaxWord  int
}

type SummarizeOption func(o *SummarizeOptionImpl)

func WithSummarizeProvider(provider string) SummarizeOption {
	return func(o *SummarizeOptionImpl) {
		o.Provider = provider
	}
}

func WithSummarizeModel(model string) SummarizeOption {
	return func(o *SummarizeOptionImpl) {
		o.Model = model
	}
}

func WithSummarizeMinWord(minWord int) SummarizeOption {
	return func(o *SummarizeOptionImpl) {
		o.MinWord = minWord
	}
}

func WithSummarizeMaxWord(maxWord int) SummarizeOption {
	return func(o *SummarizeOptionImpl) {
		o.MaxWord = maxWord
	}
}

func WithSummarizePrompt(prompt string) SummarizeOption {
	return func(o *SummarizeOptionImpl) {
		o.Prompt = prompt
	}
}
