package contract

import (
	"encoding/json"

	"github.com/bytedance/sonic"
	"github.com/gonotelm-lab/gonotelm/internal/core/valobj"
	artifactentity "github.com/gonotelm-lab/gonotelm/internal/domain/artifact/entity"
	sourcesearchent "github.com/gonotelm-lab/gonotelm/internal/domain/sourcesearch/entity"
	pkgerr "github.com/gonotelm-lab/gonotelm/pkg/errors"
)

// ArtifactTaskTypePrefix 是 artifact 生成任务在 flow 中的 task type 前缀。
const ArtifactTaskTypePrefix = "artifact."

// ArtifactTaskTypes 列出 worker 需要注册消费的全部 artifact 任务类型。
// note 不需要异步生成，不在此列表中。
var ArtifactTaskTypes = []string{
	ArtifactTaskType(artifactentity.KindMindmap),
	ArtifactTaskType(artifactentity.KindReport),
	ArtifactTaskType(artifactentity.KindInfoGraphic),
	ArtifactTaskType(artifactentity.KindAudioOverview),
	ArtifactTaskType(artifactentity.KindFlashcard),
	ArtifactTaskType(artifactentity.KindQuiz),
	ArtifactTaskType(artifactentity.KindDataTable),
	ArtifactTaskType(artifactentity.KindSlides),
	ArtifactTaskType(artifactentity.KindVideoOverview),
}

// ArtifactTaskType 返回 notelm 提交给 worker 的 flow task type。
func ArtifactTaskType(kind artifactentity.Kind) string {
	return ArtifactTaskTypePrefix + kind.String()
}

// ArtifactWorkerInput / ArtifactWorkerOutput are the cross-process wire contract between
// notelm (submit + sync) and worker (generate) via flow task payload/result.
type ArtifactWorkerInput struct {
	ArtifactId string          `json:"artifact_id"`
	NotebookId string          `json:"notebook_id"`
	UserId     string          `json:"user_id"`
	SourceIds  []string        `json:"source_ids"`
	Kind       string          `json:"kind"` // artifact kind
	Payload    json.RawMessage `json:"payload"`
}

func (i *ArtifactWorkerInput) Marshal() ([]byte, error) {
	return sonic.Marshal(i)
}

type ArtifactWorkerOutput struct {
	Title      string `json:"title"`
	Result     []byte `json:"result"`
	ResultKind string `json:"result_kind"`
}

const SourceSearchTaskType = "sourcesearch"

type SourceSearchWorkerInput struct {
	UserId     valobj.Uid     `json:"user_id"`
	NotebookId valobj.Id      `json:"notebook_id"`
	Lang       string         `json:"lang,omitempty"`
	Query      string         `json:"query"`
	SearchKind string         `json:"search_kind"`      // search kind, fast research or deep research
	Count      int            `json:"count"`            // want count
	SourceType string         `json:"source_type"`      // web or others
	Extras     map[string]any `json:"extras,omitempty"` // extras parameters for searching
}

func (s *SourceSearchWorkerInput) Marshal() ([]byte, error) {
	return sonic.Marshal(s)
}

func (i *SourceSearchWorkerInput) Validate() error {
	if i == nil {
		return pkgerr.ErrParams.Msg("input is nil")
	}

	if i.Query == "" {
		return pkgerr.ErrParams.Msg("query is empty")
	}

	if !sourcesearchent.IsSearchKindSupported(i.SearchKind) {
		return pkgerr.ErrParams.Msgf("search kind %s not supported", i.SearchKind)
	}

	if !sourcesearchent.IsSourceTypeSupported(i.SourceType) {
		return pkgerr.ErrParams.Msgf("source type %s not supported", i.SourceType)
	}

	return nil
}

type SourceSearchWorkerOuputItem struct {
	Url     string `json:"url"`
	Title   string `json:"title"`
	Content string `json:"content,omitempty"`
	Summary string `json:"summary,omitempty"`
}

type SourceSearchWorkerOutput struct {
	Items []*SourceSearchWorkerOuputItem `json:"items,omitempty"`
}
