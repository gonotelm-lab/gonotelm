package notelm

import (
	stdcontext "context"
	"sync"

	"github.com/cloudwego/hertz/pkg/app/server"
	"github.com/cloudwego/hertz/pkg/common/config"
	artifactapp "github.com/gonotelm-lab/gonotelm/internal/application/notelm/artifact"
	chatsuggest "github.com/gonotelm-lab/gonotelm/internal/application/notelm/chat/suggestion"
	"github.com/gonotelm-lab/gonotelm/internal/application/shared/cleanup"
	"github.com/gonotelm-lab/gonotelm/internal/conf"
	artifactrepo "github.com/gonotelm-lab/gonotelm/internal/domain/artifact/repository"
	chatrepo "github.com/gonotelm-lab/gonotelm/internal/domain/chat/repository"
	favouriterepo "github.com/gonotelm-lab/gonotelm/internal/domain/favourite/repository"
	favouriteservice "github.com/gonotelm-lab/gonotelm/internal/domain/favourite/service"
	identrepo "github.com/gonotelm-lab/gonotelm/internal/domain/identity/repository"
	identityservice "github.com/gonotelm-lab/gonotelm/internal/domain/identity/service"
	notebookrepo "github.com/gonotelm-lab/gonotelm/internal/domain/notebook/repository"
	notebookservice "github.com/gonotelm-lab/gonotelm/internal/domain/notebook/service"
	pinrepo "github.com/gonotelm-lab/gonotelm/internal/domain/pin/repository"
	pinservice "github.com/gonotelm-lab/gonotelm/internal/domain/pin/service"
	sourcerepo "github.com/gonotelm-lab/gonotelm/internal/domain/source/repository"
	sourcesearchrepo "github.com/gonotelm-lab/gonotelm/internal/domain/sourcesearch/repository"
	"github.com/gonotelm-lab/gonotelm/internal/infrastructure/eventbus"
	"github.com/gonotelm-lab/gonotelm/internal/infrastructure/flow"
	llmchat "github.com/gonotelm-lab/gonotelm/internal/infrastructure/llm/chat"
	authapi "github.com/gonotelm-lab/gonotelm/internal/interfaces/api/notelm/auth"
	chatapi "github.com/gonotelm-lab/gonotelm/internal/interfaces/api/notelm/chat"
	favouriteapi "github.com/gonotelm-lab/gonotelm/internal/interfaces/api/notelm/favourite"
	notebookapi "github.com/gonotelm-lab/gonotelm/internal/interfaces/api/notelm/notebook"
	"github.com/gonotelm-lab/gonotelm/internal/interfaces/api/notelm/schema"
	sourceapi "github.com/gonotelm-lab/gonotelm/internal/interfaces/api/notelm/source"
	sourcesearchapi "github.com/gonotelm-lab/gonotelm/internal/interfaces/api/notelm/sourcesearch"
	studioapi "github.com/gonotelm-lab/gonotelm/internal/interfaces/api/notelm/studio"
	userapi "github.com/gonotelm-lab/gonotelm/internal/interfaces/api/notelm/user"
	"github.com/gonotelm-lab/gonotelm/internal/interfaces/api/notelm/webhook"
	"github.com/gonotelm-lab/gonotelm/internal/port"
	"github.com/gonotelm-lab/gonotelm/pkg/http"
	"github.com/gonotelm-lab/gonotelm/pkg/http/middleware"
)

// ServerDeps 是 HTTP 层唯一的注入面：deps 里的字段按功能域裁剪后传给各子包。
type ServerDeps struct {
	RootCtx stdcontext.Context

	NotebookRepo           notebookrepo.Repository
	NotebookMemberRepo     notebookrepo.MemberRepository
	PinRepo                pinrepo.Repository
	PinService             *pinservice.Service
	FavouriteRepo          favouriterepo.Repository
	FavouriteNotebookRepo  favouriterepo.NotebookRepository
	FavouriteService       *favouriteservice.Service
	NotebookAccessService  *notebookservice.AccessService
	SourceRepo             sourcerepo.Repository
	ObjectStore            port.ObjectStore
	KeyFactory             port.StoreKeyFactory
	SourceDocRepo          sourcerepo.SourceDocRepository
	ArtifactRepo           artifactrepo.Repository
	StylePreviewRepo       artifactrepo.StylePreviewRepository
	ChatRepo               chatrepo.ChatRepository
	ChatMessageRepo        chatrepo.MessageRepository
	ChatContextMessageRepo chatrepo.ContextMessageRepository
	ChatStreamTaskRepo     chatrepo.StreamTaskRepository
	ChatSuggestionRepo     chatrepo.SuggestionRepository
	ProviderRegistry       identrepo.ProviderRegistry
	OAuthStateRepo         identrepo.OAuthStateRepository
	UserRepo               identrepo.UserRepository
	UserSessionRepo        identrepo.UserSessionRepository
	SourceSearchRepo       sourcesearchrepo.Repository

	UserService          *identityservice.UserService
	SignupService        *identityservice.SignupService
	PasswordResetService *identityservice.PasswordResetService
	VerifyMailer         identrepo.EmailVerificationMailer
	ResetMailer          identrepo.PasswordResetMailer

	ChatSuggestService        *chatsuggest.Service
	EventBus                  eventbus.Publisher
	WaitGroup                 *sync.WaitGroup
	LLMGateway                *llmchat.Gateway
	DistLock                  port.DistributedLock
	Summarizer                port.Summarizer
	NotebookAIDescriptionRepo notebookrepo.AIDescriptionRepository

	FlowClient flow.TaskClient
	Poller     artifactapp.Poller

	Cleaner *cleanup.Cleaner

	TitleMaker port.TitleMaker
}

// Server HTTP 服务本体：只持有各功能域子 Server
type Server struct {
	h *server.Hertz

	authServer         *authapi.Server
	notebookServer     *notebookapi.Server
	sourceServer       *sourceapi.Server
	chatServer         *chatapi.Server
	studioServer       *studioapi.Server
	userServer         *userapi.Server
	favouriteServer    *favouriteapi.Server
	webhookServer      *webhook.Server
	sourceSearchServer *sourcesearchapi.Server
}

func NewServer(
	deps ServerDeps,
) *Server {
	hzOpts := []config.Option{
		server.WithCustomBinder(http.NewCanonicalBinder()),
		server.WithHostPorts(conf.NotelmGlobal().Api.HostPort()),
		server.WithExitWaitTime(conf.NotelmGlobal().Api.ExitWaitTimeout),
		server.WithDisablePrintRoute(true),
	}
	hz := server.New(hzOpts...)
	hz.Use(
		middleware.Tracing("notelm"),
		middleware.Recovery(),
		middleware.CORS(middleware.CORSConfig{
			AllowOrigins: conf.NotelmGlobal().Cors.AllowOrigins,
			AllowHeaders: []string{schema.CSRFHeaderName},
		}),
		middleware.Logging(middleware.WithLogAllError(conf.NotelmGlobal().IsDev())),
	)

	s := &Server{
		h: hz,

		authServer: authapi.NewServer(authapi.Deps{
			ProviderRegistry:        deps.ProviderRegistry,
			OAuthStateRepo:          deps.OAuthStateRepo,
			UserService:             deps.UserService,
			SignupService:           deps.SignupService,
			PasswordResetService:    deps.PasswordResetService,
			UserSessionRepo:         deps.UserSessionRepo,
			EmailVerificationMailer: deps.VerifyMailer,
			PasswordResetMailer:     deps.ResetMailer,
		}),

		notebookServer: notebookapi.NewServer(notebookapi.Deps{
			NotebookRepo:          deps.NotebookRepo,
			MemberRepo:            deps.NotebookMemberRepo,
			PinRepo:               deps.PinRepo,
			PinService:            deps.PinService,
			FavouriteRepo:         deps.FavouriteRepo,
			NotebookAccessService: deps.NotebookAccessService,
			SourceRepo:            deps.SourceRepo,
			EventBus:              deps.EventBus,
			DistLock:              deps.DistLock,
			Summarizer:            deps.Summarizer,
			AIDescriptionRepo:     deps.NotebookAIDescriptionRepo,
			Cleaner:               deps.Cleaner,
			UserRepo:              deps.UserRepo,
			ObjectStore:           deps.ObjectStore,
			KeyFactory:            deps.KeyFactory,
		}),

		sourceServer: sourceapi.NewServer(sourceapi.Deps{
			SourceRepo:            deps.SourceRepo,
			NotebookAccessService: deps.NotebookAccessService,
			ObjectStore:           deps.ObjectStore,
			KeyFactory:            deps.KeyFactory,
			SourceDocRepo:         deps.SourceDocRepo,
			EventBus:              deps.EventBus,
			Cleaner:               deps.Cleaner,
		}),

		chatServer: chatapi.NewServer(chatapi.Deps{
			WaitGroup:              deps.WaitGroup,
			DistLock:               deps.DistLock,
			NotebookRepo:           deps.NotebookRepo,
			NotebookAccessService:  deps.NotebookAccessService,
			ChatRepo:               deps.ChatRepo,
			ChatMessageRepo:        deps.ChatMessageRepo,
			ChatContextMessageRepo: deps.ChatContextMessageRepo,
			ChatStreamTaskRepo:     deps.ChatStreamTaskRepo,
			ChatSuggestionRepo:     deps.ChatSuggestionRepo,
			SourceRepo:             deps.SourceRepo,
			ObjectStore:            deps.ObjectStore,
			SourceDocRepo:          deps.SourceDocRepo,
			LLMGateway:             deps.LLMGateway,
			EventBus:               deps.EventBus,
			ChatSuggestService:     deps.ChatSuggestService,
		}),

		studioServer: studioapi.NewServer(studioapi.Deps{
			WaitGroup:             deps.WaitGroup,
			ArtifactRepo:          deps.ArtifactRepo,
			StylePreviewRepo:      deps.StylePreviewRepo,
			NotebookRepo:          deps.NotebookRepo,
			NotebookAccessService: deps.NotebookAccessService,
			SourceRepo:            deps.SourceRepo,
			ChatRepo:              deps.ChatRepo,
			ChatMessageRepo:       deps.ChatMessageRepo,
			FlowClient:            deps.FlowClient,
			Poller:                deps.Poller,
			EventBus:              deps.EventBus,
			TitleMaker:            deps.TitleMaker,
			ObjectStore:           deps.ObjectStore,
			KeyFactory:            deps.KeyFactory,
			Cleaner:               deps.Cleaner,
		}),

		userServer: userapi.NewServer(userapi.Deps{
			UserRepo:    deps.UserRepo,
			UserService: deps.UserService,
			ObjectStore: deps.ObjectStore,
			KeyFactory:  deps.KeyFactory,
		}),

		favouriteServer: favouriteapi.NewServer(favouriteapi.Deps{
			FavouriteRepo:         deps.FavouriteRepo,
			FavouriteNotebookRepo: deps.FavouriteNotebookRepo,
			FavouriteService:      deps.FavouriteService,
			NotebookRepo:          deps.NotebookRepo,
			NotebookAccessService: deps.NotebookAccessService,
			UserRepo:              deps.UserRepo,
			ObjectStore:           deps.ObjectStore,
			DistLock:              deps.DistLock,
		}),

		sourceSearchServer: sourcesearchapi.NewServer(sourcesearchapi.Deps{
			SourceSearchRepo:      deps.SourceSearchRepo,
			NotebookAccessService: deps.NotebookAccessService,
			FlowClient:            deps.FlowClient,
		}),
	}

	s.webhookServer = webhook.NewServer(deps.Cleaner)

	s.registerRoutes()

	return s
}

func (s *Server) registerRoutes() {
	s.webhookServer.RegisterRoutes(s.h)

	v1Group := s.h.Group("/api/v1", s.csrfMiddleware())
	{
		v1AuthedGroup := v1Group.Group("/", s.authServer.Authenticate())
		{
			s.notebookServer.RegisterRoutes(v1AuthedGroup)
			s.sourceServer.RegisterRoutes(v1AuthedGroup)
			s.chatServer.RegisterRoutes(v1AuthedGroup)
			s.studioServer.RegisterRoutes(v1AuthedGroup)
			s.userServer.RegisterRoutes(v1AuthedGroup)
			s.favouriteServer.RegisterRoutes(v1AuthedGroup)
			s.authServer.RegisterAuthedRoutes(v1AuthedGroup)
			s.sourceSearchServer.RegisterRoutes(v1AuthedGroup)
		}

		s.authServer.RegisterPublicRoutes(v1Group)
	}
}

func (s *Server) Hertz() *server.Hertz { return s.h }

func (s *Server) Run() {
	s.h.Spin()
}
