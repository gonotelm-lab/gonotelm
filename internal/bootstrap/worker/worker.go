package worker

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"github.com/gonotelm-lab/gonotelm/internal/application/shared/contract"
	artifactworker "github.com/gonotelm-lab/gonotelm/internal/application/worker/artifact/types"
	sourcesearchworker "github.com/gonotelm-lab/gonotelm/internal/application/worker/sourcesearch"
	bootshared "github.com/gonotelm-lab/gonotelm/internal/bootstrap/shared"
	"github.com/gonotelm-lab/gonotelm/internal/conf"
	"github.com/gonotelm-lab/gonotelm/internal/domain/source/service/agentize"
	"github.com/gonotelm-lab/gonotelm/internal/infrastructure/adapter/websearch"
	llmchat "github.com/gonotelm-lab/gonotelm/internal/infrastructure/llm/chat"
	"github.com/gonotelm-lab/gonotelm/internal/infrastructure/repository"
	artifactentry "github.com/gonotelm-lab/gonotelm/internal/interfaces/entrypoint/worker/artifact"
	"github.com/gonotelm-lab/gonotelm/internal/interfaces/entrypoint/worker/sourcesearch"
	"github.com/gonotelm-lab/gonotelm/pkg/trace"

	flowworker "github.com/gonotelm-lab/flow/client/worker"

	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const workerNamePrefix = "gnw-"

type Worker struct {
	shared      *bootshared.Infra
	flowClients []*flowworker.Client
	cancel      context.CancelFunc
}

func New(ctx context.Context, cfg *conf.WorkerConfig) (*Worker, error) {
	shared, err := bootshared.NewInfra(ctx, &cfg.InfraConfig)
	if err != nil {
		return nil, err
	}

	if err := trace.Init(ctx, cfg.OtelTrace); err != nil {
		slog.ErrorContext(ctx, fmt.Sprintf("[sourcejob.bootstrap] can not init trace: %v", err))
	}

	conn, err := grpc.NewClient(
		cfg.Flow.Addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithStatsHandler(otelgrpc.NewClientHandler()),
	)
	if err != nil {
		shared.Close(ctx)
		return nil, err
	}

	sourceRepo := repository.NewSourceRepository(shared.Database.SourceStore)
	sourceDocRepo := repository.NewSourceDocRepository(
		shared.Embedder,
		shared.VectorDatabase.SourceDocStore,
		repository.SourceDocRepositoryConfig{
			EmbedBatchSize:      cfg.Embedding.BatchSize,
			EmbedMaxConcurrency: cfg.Embedding.MaxConcurrency,
		},
	)
	agentizeService := agentize.NewService(agentize.Config{}, sourceRepo, shared.ObjectStore, sourceDocRepo)

	artifactWorkerDeps := &artifactworker.WorkerDeps{
		Agentize:             agentizeService,
		LLMGateway:           shared.LLMGateway,
		Text2Image:           shared.Text2Image,
		Text2Audio:           shared.Text2Audio,
		Sandbox:              shared.SandboxGateway,
		SandboxRepository:    repository.NewSandboxRepository(shared.Cache.SandboxCache),
		DistLock:             shared.DistLock,
		ObjectStorage:        shared.ObjectStore,
		KeyFactory:           shared.KeyFactory,
		CheckpointRepository: repository.NewCheckpointRepository(shared.Database.WorkerCheckpointStore),
		ArtifactRepo:         repository.NewArtifactRepository(shared.Database.ArtifactStore),
	}

	webSearcher, err := websearch.New(websearch.Type(cfg.WebSearch.Type), cfg.WebSearch.Any())
	if err != nil {
		slog.ErrorContext(ctx, "init websearch err", slog.Any("err", err))
	}

	chatModel, err := shared.LLMGateway.GetChatModel(llmchat.ProviderDeepSeek)
	if err != nil {
		slog.ErrorContext(ctx, "init source search chat model err", slog.Any("err", err))
	}

	app := &Worker{shared: shared}

	// register artifact workers
	for _, taskType := range contract.ArtifactTaskTypes {
		wcfg := flowworker.ConfigWithDefaults(flowworker.Config{
			Namespace:         cfg.Flow.Namespace,
			APIKey:            cfg.Flow.APIKey,
			TaskType:          taskType,
			Name:              workerNamePrefix + strings.TrimPrefix(taskType, contract.ArtifactTaskTypePrefix),
			MaxConcurrency:    cfg.Worker.MaxConcurrency,
			HeartbeatInterval: cfg.Worker.Heartbeat,
		})
		workerClient := flowworker.NewWithConn(conn, wcfg)
		artifactentry.Register(workerClient, artifactWorkerDeps)
		app.flowClients = append(app.flowClients, workerClient)
	}

	sourceSearchWorkerConfig := flowworker.ConfigWithDefaults(flowworker.Config{
		Namespace:         cfg.Flow.Namespace,
		APIKey:            cfg.Flow.APIKey,
		TaskType:          contract.SourceSearchTaskType,
		Name:              workerNamePrefix + contract.SourceSearchTaskType,
		MaxConcurrency:    cfg.Worker.MaxConcurrency,
		HeartbeatInterval: cfg.Worker.Heartbeat,
	})
	sourceSearchWorkerClient := flowworker.NewWithConn(conn, sourceSearchWorkerConfig)
	sourcesearch.Register(sourceSearchWorkerClient, sourcesearchworker.Deps{
		WebSearcher: webSearcher,
		ChatModel:   chatModel,
	})
	app.flowClients = append(app.flowClients, sourceSearchWorkerClient)

	return app, nil
}

func (a *Worker) Run(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	a.cancel = cancel
	defer a.cancel()

	for _, c := range a.flowClients {
		if err := c.Start(); err != nil {
			return err
		}
	}
	<-ctx.Done()
	return nil
}

func (a *Worker) Close(ctx context.Context) error {
	if a.cancel != nil {
		a.cancel()
	}
	var firstErr error
	for _, c := range a.flowClients {
		if err := c.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	if err := a.shared.Close(ctx); err != nil && firstErr == nil {
		firstErr = err
	}
	return firstErr
}
