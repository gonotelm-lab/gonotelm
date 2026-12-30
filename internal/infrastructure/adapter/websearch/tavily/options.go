package tavily

import "github.com/gonotelm-lab/gonotelm/internal/port"

// tavilyOption 保存可通过 WebSearchOption 覆盖的 Tavily 搜索参数。
type tavilyOption struct {
	ChunksPerSource          int
	Topic                    string
	TimeRange                string
	StartDate                string
	EndDate                  string
	IncludePublishedDate     bool
	FilterByPublishedDate    bool
	MaxAgeHours              *int
	IncludeAnswer            bool
	IncludeRawContent        bool
	IncludeImages            bool
	IncludeImageDescriptions bool
	IncludeFavicon           bool
	IncludeDomains           []string
	ExcludeDomains           []string
	IncludeDomainsMode       string
	Country                  string
	Language                 string
	FilterByLanguage         bool
	AutoParameters           bool
	ExactMatch               bool
	IncludeUsage             bool
	SafeSearch               bool
}

func (p *payload) applyOption(o *tavilyOption) {
	p.ChunksPerSource = o.ChunksPerSource
	p.Topic = o.Topic
	p.TimeRange = o.TimeRange
	p.StartDate = o.StartDate
	p.EndDate = o.EndDate
	p.IncludePublishedDate = o.IncludePublishedDate
	p.FilterByPublishedDate = o.FilterByPublishedDate
	p.MaxAgeHours = o.MaxAgeHours
	p.IncludeAnswer = o.IncludeAnswer
	p.IncludeRawContent = o.IncludeRawContent
	p.IncludeImages = o.IncludeImages
	p.IncludeImageDescriptions = o.IncludeImageDescriptions
	p.IncludeFavicon = o.IncludeFavicon
	p.IncludeDomains = o.IncludeDomains
	p.ExcludeDomains = o.ExcludeDomains
	p.IncludeDomainsMode = o.IncludeDomainsMode
	p.Country = o.Country
	p.Language = o.Language
	p.FilterByLanguage = o.FilterByLanguage
	p.AutoParameters = o.AutoParameters
	p.ExactMatch = o.ExactMatch
	p.IncludeUsage = o.IncludeUsage
	p.SafeSearch = o.SafeSearch
}

func WithChunksPerSource(chunksPerSource int) port.WebSearchOption {
	return port.WrapCustomWebSearchOption(func(o *tavilyOption) {
		o.ChunksPerSource = chunksPerSource
	})
}

func WithTopic(topic string) port.WebSearchOption {
	return port.WrapCustomWebSearchOption(func(o *tavilyOption) {
		o.Topic = topic
	})
}

func WithTimeRange(timeRange string) port.WebSearchOption {
	return port.WrapCustomWebSearchOption(func(o *tavilyOption) {
		o.TimeRange = timeRange
	})
}

func WithStartDate(startDate string) port.WebSearchOption {
	return port.WrapCustomWebSearchOption(func(o *tavilyOption) {
		o.StartDate = startDate
	})
}

func WithEndDate(endDate string) port.WebSearchOption {
	return port.WrapCustomWebSearchOption(func(o *tavilyOption) {
		o.EndDate = endDate
	})
}

func WithIncludePublishedDate(include bool) port.WebSearchOption {
	return port.WrapCustomWebSearchOption(func(o *tavilyOption) {
		o.IncludePublishedDate = include
	})
}

func WithFilterByPublishedDate(filter bool) port.WebSearchOption {
	return port.WrapCustomWebSearchOption(func(o *tavilyOption) {
		o.FilterByPublishedDate = filter
	})
}

func WithMaxAgeHours(maxAgeHours int) port.WebSearchOption {
	return port.WrapCustomWebSearchOption(func(o *tavilyOption) {
		o.MaxAgeHours = &maxAgeHours
	})
}

func WithIncludeAnswer(include bool) port.WebSearchOption {
	return port.WrapCustomWebSearchOption(func(o *tavilyOption) {
		o.IncludeAnswer = include
	})
}

func WithIncludeRawContent(include bool) port.WebSearchOption {
	return port.WrapCustomWebSearchOption(func(o *tavilyOption) {
		o.IncludeRawContent = include
	})
}

func WithIncludeImages(include bool) port.WebSearchOption {
	return port.WrapCustomWebSearchOption(func(o *tavilyOption) {
		o.IncludeImages = include
	})
}

func WithIncludeImageDescriptions(include bool) port.WebSearchOption {
	return port.WrapCustomWebSearchOption(func(o *tavilyOption) {
		o.IncludeImageDescriptions = include
	})
}

func WithIncludeFavicon(include bool) port.WebSearchOption {
	return port.WrapCustomWebSearchOption(func(o *tavilyOption) {
		o.IncludeFavicon = include
	})
}

func WithIncludeDomains(domains ...string) port.WebSearchOption {
	return port.WrapCustomWebSearchOption(func(o *tavilyOption) {
		o.IncludeDomains = append([]string(nil), domains...)
	})
}

func WithExcludeDomains(domains ...string) port.WebSearchOption {
	return port.WrapCustomWebSearchOption(func(o *tavilyOption) {
		o.ExcludeDomains = append([]string(nil), domains...)
	})
}

func WithIncludeDomainsMode(mode string) port.WebSearchOption {
	return port.WrapCustomWebSearchOption(func(o *tavilyOption) {
		o.IncludeDomainsMode = mode
	})
}

func WithCountry(country string) port.WebSearchOption {
	return port.WrapCustomWebSearchOption(func(o *tavilyOption) {
		o.Country = country
	})
}

func WithLanguage(language string) port.WebSearchOption {
	return port.WrapCustomWebSearchOption(func(o *tavilyOption) {
		o.Language = language
	})
}

func WithFilterByLanguage(filter bool) port.WebSearchOption {
	return port.WrapCustomWebSearchOption(func(o *tavilyOption) {
		o.FilterByLanguage = filter
	})
}

func WithAutoParameters(auto bool) port.WebSearchOption {
	return port.WrapCustomWebSearchOption(func(o *tavilyOption) {
		o.AutoParameters = auto
	})
}

func WithExactMatch(exact bool) port.WebSearchOption {
	return port.WrapCustomWebSearchOption(func(o *tavilyOption) {
		o.ExactMatch = exact
	})
}

func WithIncludeUsage(include bool) port.WebSearchOption {
	return port.WrapCustomWebSearchOption(func(o *tavilyOption) {
		o.IncludeUsage = include
	})
}

func WithSafeSearch(safe bool) port.WebSearchOption {
	return port.WrapCustomWebSearchOption(func(o *tavilyOption) {
		o.SafeSearch = safe
	})
}
