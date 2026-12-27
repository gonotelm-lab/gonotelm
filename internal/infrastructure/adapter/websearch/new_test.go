package websearch

import (
	"testing"
)

func TestNew(t *testing.T) {
	var c any
	_, err := New(TavilyType, c)
	t.Log(err)
}
