package websearch

import (
	"fmt"
	"reflect"

	"github.com/gonotelm-lab/gonotelm/internal/infrastructure/adapter/websearch/tavily"
	"github.com/gonotelm-lab/gonotelm/internal/port"
)

type Type string

const (
	TavilyType Type = "tavily"
)

func New[C tavily.Config | any](t Type, c C) (port.WebSearcher, error) {
	vc := reflect.ValueOf(c)
	if !vc.IsValid() || (vc.Kind() == reflect.Interface && vc.IsNil()) {
		return nil, fmt.Errorf("config is nil")
	}

	switch t {
	case TavilyType:
		tc, ok := any(c).(tavily.Config)
		if !ok {
			return nil, fmt.Errorf("tavily config type mismatch")
		}

		return tavily.New(tc), nil
	}

	return nil, fmt.Errorf("unsupported %s websearcher", t)
}
