package tavily

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"github.com/gonotelm-lab/gonotelm/internal/port"
	"github.com/gonotelm-lab/gonotelm/pkg/errors"
	"github.com/gonotelm-lab/gonotelm/pkg/httpclient"
)

const (
	defaultHost = "https://api.tavily.com"
)

type Config struct {
	Host   string
	APIKey string
}

func (c *Config) applyDefaults() {
	if c.Host == "" {
		c.Host = defaultHost
	}
}

type impl struct {
	c  Config
	hc *http.Client
}

func New(c Config) port.WebSearcher {
	c.applyDefaults()
	builder := httpclient.NewBuilder(nil)

	return &impl{
		hc: builder.Build(),
		c:  c,
	}
}

// https://docs.tavily.com/documentation/api-reference/endpoint/search?landing=docs.tavily.com%2F
type payload struct {
	Query                    string   `json:"query" jsonschema_description:"The query text to search the web for"`                                                            // required
	SearchDepth              string   `json:"search_depth,omitempty" jsonschema_description:"Optional search depth: basic, advanced, fast or ultra-fast. Defaults to basic."` // advanced | basic | fast | ultra-fast, default is basic
	ChunksPerSource          int      `json:"chunks_per_source,omitempty" jsonschema_description:"Optional number of content chunks per source (1-3)."`                       // 1<=x<=3 default 3
	MaxResults               int      `json:"max_results,omitempty" jsonschema_description:"Optional number of results to return (0-20, default 10)."`                        // 0<=x<=20 default 10
	Topic                    string   `json:"topic,omitempty" jsonschema_description:"Optional topic: general, news or finance. Defaults to general."`                        // general | news | finance, default is general
	TimeRange                string   `json:"time_range,omitempty" jsonschema_description:"Optional time range: day, week, month, year, d, w, m or y."`                       // day | week | month | year | d | w | m | y
	StartDate                string   `json:"start_date,omitempty" jsonschema_description:"Optional start date in YYYY-MM-DD format."`                                        // Example: 2025-02-09
	EndDate                  string   `json:"end_date,omitempty" jsonschema_description:"Optional end date in YYYY-MM-DD format."`                                            // Example: 2025-12-29
	IncludePublishedDate     bool     `json:"include_published_date,omitempty" jsonschema_description:"Whether to include the published date of each result."`
	FilterByPublishedDate    bool     `json:"filter_by_published_date,omitempty" jsonschema_description:"Whether to filter results by published date."`
	MaxAgeHours              *int     `json:"max_age_hours,omitempty" jsonschema_description:"Optional maximum age of results in hours. Use 0 for live content, -1 for cached content."` // unset |  1 to 720 | 0 | -1
	IncludeAnswer            bool     `json:"include_answer,omitempty" jsonschema_description:"Whether to include a short answer generated from the search results."`
	IncludeRawContent        bool     `json:"include_raw_content,omitempty" jsonschema_description:"Whether to include the raw content of each result."`
	IncludeImages            bool     `json:"include_images,omitempty" jsonschema_description:"Whether to include images in the response."`
	IncludeImageDescriptions bool     `json:"include_image_descriptions,omitempty" jsonschema_description:"Whether to include descriptions for returned images."`
	IncludeFavicon           bool     `json:"include_favicon,omitempty" jsonschema_description:"Whether to include the favicon URL of each result."`
	IncludeDomains           []string `json:"include_domains,omitempty" jsonschema_description:"Optional list of domains to include in the search."`
	ExcludeDomains           []string `json:"exclude_domains,omitempty" jsonschema_description:"Optional list of domains to exclude from the search."`
	IncludeDomainsMode       string   `json:"include_domains_mode,omitempty" jsonschema_description:"Optional mode for include_domains: restrict or prefer."` // restrict | prefer
	// https://docs.tavily.com/documentation/api-reference/endpoint/search?landing=docs.tavily.com%2F#body-country
	Country string `json:"country,omitempty" jsonschema_description:"Optional two-letter country code to boost results from."`
	// https://docs.tavily.com/documentation/api-reference/endpoint/search?landing=docs.tavily.com%2F#body-language
	// ISO 639-1 code
	Language         string `json:"language,omitempty" jsonschema_description:"Optional ISO 639-1 language code for results."`
	FilterByLanguage bool   `json:"filter_by_language,omitempty" jsonschema_description:"Whether to filter results by language."`
	AutoParameters   bool   `json:"auto_parameters,omitempty" jsonschema_description:"Whether to let Tavily automatically choose search parameters."`
	ExactMatch       bool   `json:"exact_match,omitempty" jsonschema_description:"Whether to require exact phrase matching."`
	IncludeUsage     bool   `json:"include_usage,omitempty" jsonschema_description:"Whether to include API usage information in the response."`
	SafeSearch       bool   `json:"safe_search,omitempty" jsonschema_description:"Whether to enable safe search."`
}

// https://docs.tavily.com/documentation/api-reference/endpoint/search?landing=docs.tavily.com%2F
type response struct {
	Query          string         `json:"query"`
	Answer         string         `json:"answer,omitempty"`
	Images         []image        `json:"images"`
	Results        []result       `json:"results"`
	AutoParameters map[string]any `json:"auto_parameters,omitempty"`
	ResponseTime   float64        `json:"response_time"`
	Usage          *usage         `json:"usage,omitempty"`
	RequestId      string         `json:"request_id"`
}

type image struct {
	Url         string `json:"url"`
	Description string `json:"description,omitempty"`
}

type result struct {
	Title         string  `json:"title"`
	Url           string  `json:"url"`
	Content       string  `json:"content"`
	Score         float64 `json:"score"`
	RawContent    *string `json:"raw_content,omitempty"`
	PublishedDate *string `json:"published_date,omitempty"`
	Favicon       string  `json:"favicon,omitempty"`
	Images        []image `json:"images,omitempty"`
	Id            string  `json:"id"`
}

type usage struct {
	Credits int `json:"credits"`
}

func (m *impl) Search(ctx context.Context, q *port.WebSearchQuery, opts ...port.WebSearchOption) (*port.WebSearchResult, error) {
	if q == nil || strings.TrimSpace(q.Query) == "" {
		return nil, errors.ErrParams.Msg("tavily: search query is required")
	}

	tavilyOpt := port.GetCustomWebSearchOption(&tavilyOption{Topic: "general"}, opts...)

	if q.Count <= 0 {
		q.Count = 10
	}

	depth := "basic"
	switch q.Depth {
	case port.WebSearchDepthFast:
		depth = "basic"
	case port.WebSearchDepthDeep:
		depth = "advanced"
	}

	p := &payload{
		Query:       q.Query,
		SearchDepth: depth,
		MaxResults:  q.Count,
	}
	p.applyOption(tavilyOpt)

	return m.doSearch(ctx, p)
}

func (m *impl) doSearch(ctx context.Context, p *payload) (*port.WebSearchResult, error) {
	if p == nil || strings.TrimSpace(p.Query) == "" {
		return nil, errors.ErrParams.Msg("tavily: search query is required")
	}
	if m.c.APIKey == "" {
		return nil, errors.New("tavily: api key is required")
	}

	body, err := json.Marshal(p)
	if err != nil {
		return nil, errors.Wrap(err, "marshal tavily search request failed")
	}

	url := strings.TrimRight(m.c.Host, "/") + "/search"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, errors.Wrap(err, "build tavily search request failed")
	}
	req.Header.Set("Authorization", "Bearer "+m.c.APIKey)
	req.Header.Set("Content-Type", "application/json")

	httpResp, err := m.hc.Do(req)
	if err != nil {
		return nil, errors.Wrap(err, "call tavily search failed")
	}
	defer httpResp.Body.Close()

	respBody, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return nil, errors.Wrap(err, "read tavily search response failed")
	}
	if httpResp.StatusCode < http.StatusOK || httpResp.StatusCode >= http.StatusMultipleChoices {
		return nil, errors.Errorf("tavily search failed: status=%d, error=%s",
			httpResp.StatusCode, tavilyErrorMessage(respBody))
	}

	var resp response
	if err := json.Unmarshal(respBody, &resp); err != nil {
		return nil, errors.Wrap(err, "decode tavily search response failed")
	}

	items := make([]*port.WebSearchResultItem, 0, len(resp.Results))
	for _, r := range resp.Results {
		items = append(items, &port.WebSearchResultItem{
			Url:     r.Url,
			Title:   r.Title,
			Content: r.Content,
		})
	}

	return &port.WebSearchResult{Items: items}, nil
}
