package entity

type SourceType string

const (
	SourceTypeWeb SourceType = "web"
)

func IsSourceTypeSupported[S string | SourceType](s S) bool {
	switch SourceType(s) {
	case SourceTypeWeb:
		return true
	}
	return false
}

func (s SourceType) IsWeb() bool {
	return s == SourceTypeWeb
}

func (s SourceType) String() string {
	return string(s)
}

type SearchKind string

const (
	SearchKindFastResearch SearchKind = "fast-research"
	SearchKindDeepResearch SearchKind = "deep-research"
)

func IsSearchKindSupported[S string | SearchKind](s S) bool {
	switch SearchKind(s) {
	case SearchKindDeepResearch, SearchKindFastResearch:
		return true
	}
	return false
}

func (s SearchKind) IsFastResearch() bool {
	return s == SearchKindFastResearch
}

func (s SearchKind) IsDeepResearch() bool {
	return s == SearchKindDeepResearch
}

func (s SearchKind) String() string {
	return string(s)
}

type SearchStatus string

const (
	SearchStatusInited  SearchStatus = "inited"
	SearchStatusSuccess SearchStatus = "success"
	SearchStatusFailure SearchStatus = "failure"
)

func (s SearchStatus) IsInited() bool {
	return s == SearchStatusInited
}

func (s SearchStatus) IsSuccess() bool {
	return s == SearchStatusSuccess
}

func (s SearchStatus) IsFailure() bool {
	return s == SearchStatusFailure
}

func (s SearchStatus) String() string {
	return string(s)
}
