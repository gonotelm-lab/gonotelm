package sourcejob

import (
	"context"

	"github.com/gonotelm-lab/gonotelm/internal/application/sourcejob/source"
	notebookrepo "github.com/gonotelm-lab/gonotelm/internal/domain/notebook/repository"
	sourcerepo "github.com/gonotelm-lab/gonotelm/internal/domain/source/repository"
	"github.com/gonotelm-lab/gonotelm/internal/infrastructure/eventbus"
	"github.com/gonotelm-lab/gonotelm/internal/port"
)

type Deps struct {
	SourceRepo       sourcerepo.Repository
	NotebookRepo     notebookrepo.Repository
	ObjectStore      port.ObjectStore
	KeyFactory       port.StoreKeyFactory
	SourceDocRepo    sourcerepo.SourceDocRepository
	EventBus         *eventbus.CompositeEventBus
	Summarizer       port.Summarizer
	ImageInterpreter port.ImageInterpreter
}

func Init(ctx context.Context, deps *Deps) {
	if err := source.RegisterPreparationConsumer(ctx,
		deps.EventBus.InterProcess,
		source.NewPrepareSourceHandler(
			deps.SourceRepo,
			deps.NotebookRepo,
			deps.ObjectStore,
			deps.KeyFactory,
			deps.SourceDocRepo,
			deps.Summarizer,
			deps.EventBus,
			deps.ImageInterpreter,
		),
	); err != nil {
		panic(err)
	}
}
