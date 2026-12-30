package sourcesearch

import (
	sourceapp "github.com/gonotelm-lab/gonotelm/internal/application/notelm/source"
	notebookservice "github.com/gonotelm-lab/gonotelm/internal/domain/notebook/service"
	"github.com/gonotelm-lab/gonotelm/internal/domain/sourcesearch/repository"
	"github.com/gonotelm-lab/gonotelm/internal/infrastructure/flow"
)

type Deps struct {
	SourceSearchRepo      repository.Repository
	FlowClient            flow.TaskClient
	NotebookAccessService *notebookservice.AccessService
}

type Server struct {
	sourceSearchHandler       *sourceapp.SearchSourceHandler
	pollSourceSearchHandler   *sourceapp.PollSearchSourceHandler
	getSourceSearchHandler    *sourceapp.GetSearchSourceHandler
	rejectSourceSearchHandler *sourceapp.RejectSearchSourceHandler
	acceptSourceSearchHanler  *sourceapp.AcceptSearchSourceHandler
	cancelSourceSearchHandler *sourceapp.CancelSearchSourceHandler
}

func NewServer(deps Deps) *Server {
	sourceSearchHandler := sourceapp.NewSearchSourceHandler(
		deps.SourceSearchRepo,
		deps.FlowClient,
		deps.NotebookAccessService,
	)
	return &Server{
		sourceSearchHandler:       sourceSearchHandler,
		pollSourceSearchHandler:   sourceSearchHandler.DerivePollHandler(),
		getSourceSearchHandler:    sourceSearchHandler.DeriveGetHandler(),
		rejectSourceSearchHandler: sourceSearchHandler.DeriveRejectHandler(),
		acceptSourceSearchHanler:  sourceSearchHandler.DeriveAcceptHandler(),
		cancelSourceSearchHandler: sourceSearchHandler.DeriveCancelHandler(),
	}
}
