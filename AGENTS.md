# AGENTS.md

GoNoteLM backend: ingests PDFs, links, and notes into a queryable knowledge base, then generates artifacts — mindmap, report, quiz, flashcard, slides, infographic, audio/video overview.

Go with a clean/layered architecture. Hertz (HTTP), PostgreSQL, Redis, Milvus (vector), ClickHouse (OLAP), MinIO (object storage), Kafka (MQ), flow (gRPC long-task queue), OpenSandbox (code execution). The web UI lives in a separate repo, `gonotelm-lab/gonotelm-web`.

## Dependency rules (hard constraints)

Dependencies point inward, toward `core`:

```
cmd → bootstrap → interfaces → application → domain → port → core
                        ↘ infrastructure ↗         pkg (standalone; internal/ never imports it)
```

- `internal/core` imports no other internal package.
- `internal/port` holds only capability interface definitions; it imports only `core` and `pkg`.
- `internal/domain/<domain>` imports only `core`, `port`, and `pkg` — never `infrastructure`, `application`, or `interfaces`.
- `pkg/` never imports `internal/`.
- Infrastructure appears only in `application`, `interfaces`, and `bootstrap`.

## Layout

```
cmd/                      4 binaries; main only does: parse -config → load conf → init log → bootstrap → Run/Close
  notelm/                 HTTP API, :7099 by default
  sourcejob/              consumes source.preparation (MQ)
  worker/                 consumes artifact.* flow tasks
  initjob/                one-shot business-data init; exits non-zero on failure or interrupt, safe to retry
  migrate/                goose schema migration (deliberately separate from initjob)

internal/
  core/                   innermost layer, zero internal dependencies
    entity/               entity base Base: Id / times / deleted / buffered domain events (AddEvent, PullEvents)
    valobj/               value objects: Id, Uid, Time, StoreKey
    event/                Event interface and Category (inprocess | interprocess)
  port/                   capability port interfaces only: ObjectStore, Summarizer, TitleMaker, ImageInterpreter, DistributedLock, Mailer, PasswordHasher
  domain/<domain>/        pure business logic; domains = artifact, chat, favourite, identity, notebook, pin, sandbox, source, worker
    entity/ vo/           aggregates and value objects; constructors validate (NewNotebook returns error), mutations call AddEvent
    repository/           interfaces and PageListSpec only — implementations always live in infrastructure
    service/              logic spanning entities/aggregates (e.g. source parse → chunk → index)
    errors/ event/        domain errors and domain events
  application/            use-case orchestration, one file per use case
    notelm/<domain>/      <usecase>.go: NewXxxHandler + XxxHandleCommand + Handle(ctx, cmd)
                          basehandler.go holds the load-and-authorize step shared by the domain's handlers
                          eventhandle/ subscribes to in-process events; suggestion/, syncer/ are background goroutines
    sourcejob/source/     PrepareSourceHandler, consuming MQ
    worker/artifact/      per-artifact generation pipelines (agent + step + prompt + validation)
    initjob/              init task registration
    shared/contract/      notelm ↔ worker cross-process wire contract (WorkerInput / WorkerOutput)
    shared/cleanup/       cross-domain delete fallback: checkpoints (flow one-shot), sweeper, webhook payload
    shared/storekey/      StoreKey → URL helper (`Resolver.ResolvePublic`); used only inside application handlers
  infrastructure/         port implementations and external components
    repository/           implements domain repository interfaces: store + mapper (persistence model ↔ entity)
    database/             GORM stores and schema/ (Postgres table models)
    cache/ olap/ vectordb/ storage/ mq/    Redis / ClickHouse / Milvus / MinIO / Kafka
    llm/                  chat, embedding, rerank, text2audio, text2image clients
    sandbox/              OpenSandbox execution environment (used by slides / video generation)
    flow/                 long-task queue client (Submit / Get / Cancel)
    adapter/              per-capability packages implementing port interfaces (objectstore, summarizer, titlemaker, imageinterpreter, redislock, mailer, password, recorder)
    eventbus/             routes by event.Category(): inprocess dispatches locally, interprocess goes to MQ; CompositeEventBus is the single publish entry point
  interfaces/             delivery layer
    api/notelm/           composition root: builds Hertz, mounts /api/v1 groups, delegates to one sub-package per domain
      auth|notebook|source|chat|studio|user|favourite/   one Server + Deps per domain, owns its handlers and routes
      schema/             request/response DTOs shared by every sub-package
    entrypoint/worker/artifact/ decodes a flow task into contract.WorkerInput and calls into application
    event/                per-process event handler registration (notelm in-process, sourcejob over MQ)
  conf/                   one config struct per binary, loading etc/<binary>.toml.tpl with env substitution; shared/ holds the common InfraConfig
  bootstrap/              composition root, one package per binary: New wires infra → repository → service → handler → interfaces in order
    shared/                Infra component registry; NewInfraWith builds the requested Components and closes them together

pkg/                      business-agnostic reusable libraries: agent, llm, pipeline, batch, errors, trace, http, testsuite…
migration/                goose(SQL) / clickhouse / milvus / msgqueue / storage DDL, shared with unit tests
etc/                      per-binary config templates (.toml.tpl); values come from .env (GONOTELM_ prefix)
deploy/dev/               local middleware docker-compose and Makefile
docs/superpowers/         design docs: specs/ for designs, plans/ for implementation plans
tests/deptest/            cross-dependency integration smoke tests
assets/                   slides templates, artifact preview images, opensandbox Dockerfile, node build scripts
```

## HTTP API layer (`internal/interfaces/api/notelm`)

- **Structure**: the root package only assembles. `server.go` builds Hertz and the groups, then calls `RegisterRoutes(g)` on each domain sub-package (`auth`, `notebook`, `source`, `chat`, `studio`, `user`); only the CSRF middleware in `middleware.go` lives beside it. A sub-package holds its own `Server` + `Deps` + handler fields, constructs them in `NewServer(deps)`, and registers its own routes — handlers live in files split by topic (e.g. `auth/oauth.go`, `auth/email.go`, `auth/password.go`, `auth/identity.go`). `/notebooks/:id/{sources,artifacts,chats}` are registered by the source/studio/chat packages, not the notebook package.
- **Routing**: `registerRoutes` in the root mounts `/api/v1` (CSRF) → `v1AuthedGroup` (`auth.Server.Authenticate()`) → every sub-package's authed routes, then the auth package's public routes against `v1Group` (only `/api/v1/auth` today). Adding an endpoint = a handler method on the sub-package `*Server` + one line in its `RegisterRoutes`. A static sibling wins over a `:param` (`/artifacts/style-previews` vs `/artifacts/:id`), so both can coexist.
- **Middleware**: global chain is `Tracing → Recovery → CORS → Logging`; CSRF is double-submit and exempts GET/HEAD/OPTIONS; auth reads the `gnlm_user_sid` cookie, puts the user in ctx (`pkgcontext.GetUserId`), and returns 401 `ErrNotLogin` when the session is missing.
- **Envelope**: `http.OkResp(c, data)` → 200 `{"code":0,"msg":"ok","data":…}`; `http.ErrResp(c, err)` writes `{code,msg}` at `InnerError.Status`. **Business errors are HTTP 200** — `ErrParams`(1000), `ErrNoRecord`(1001) and every domain error derived from them; only the 2000–2003 builtins produce 401/403; a non-`InnerError` becomes 500 `code:-999`.
- **Request binding**: `c.BindAndValidate(&req)` runs the custom binder in `pkg/http/binder.go` — `path:`/`query:`/`json:` tags, then `validator/v10` tags, then the DTO's own `Validate() error`. A plain validator failure surfaces as 200 `code:1000`.
- **Object URLs are never persisted**: only the encoded `StoreKey` is stored (mapper); every URL is resolved per request. Public-read assets (avatars, style previews) use `adapter.ObjectPublicURLer.PublicURL`; private ones (source content, artifact results) use `PresignGet`. A resolve failure normally degrades to an empty URL plus a WARN, not an API error.
- **API never resolves StoreKey → URL**: application handlers return response views that already carry complete URLs (e.g. `AvatarURL`, `ContentUrl`, `PreviewUrl`). The HTTP layer only maps app results into `schema` DTOs — no `PublicURL` / `PresignGet` / `AttachStorageURL` in `interfaces/api`. `ObjectStore` may still appear on API `Deps` solely to construct app handlers (upload / delete / presign); handler methods must not call it.
- **Error codes**: 100xxx notebook, 101xxx chat, 102xxx artifact, 103xxx source, 104xxx worker, 105xxx sandbox, 106xxx identity, 107xxx pin, 108xxx favourite. Each is declared as `errors.ErrXxx.ErrCode(n).Msg(…)`, so its HTTP status is inherited from the builtin it derives from.
- **Wiring**: `ServerDeps` in the root `server.go` is the only injection surface — add the repo field there, build it in `bootstrap/notelm/notelm.go`, map it into the sub-package's `Deps` in the root `NewServer`, and construct the application handler in that sub-package's `NewServer`. There is no route manifest to update.

## Cross-process flows

- **Artifact generation**: notelm's `GenerateArtifactHandler` builds `contract.WorkerInput` via `buildWorkerInput` and submits a long task with `flow.Submit` → worker's `entrypoint/worker/artifact` decodes it and dispatches on `kind` into `application/worker/artifact/<kind>`; results come back as `WorkerOutput`, and notelm's `artifact/syncer` polls flow task state and persists it.
- **Source ingestion**: notelm publishes the inter-process `source.preparation` event → sourcejob's `PrepareSourceHandler` parses, chunks, and embeds it into Milvus, then emits domain events back.
- **Event publishing**: entities call `AddEvent` inside their mutation methods; handlers call `PullEvents()` after a successful `Save` and hand the events to the eventbus. A publish failure is logged only — it never rolls back saved data.

## Terminology (中文用词)

Comments, docs, and copy are Chinese; pick one word per concept and keep it. A term that changes every PR reads like a machine translation and slows review down.

| Term | Meaning |
|---|---|
| 密码 | What the UI and the code already say — `ErrWeakPassword`, 改密码, 旧密码. |
| 账号 | The `users_v2` row / `entity.User`. |
| 用户 | The person using the product — 给用户推送, 用户无感. |
| 登录 | Signing in. |
| 凭证 | Any credential — 会话凭证, 验证凭证, provider 凭证. |
| 三方 | 三方登录, 三方身份. |
| 封禁 | Matches `UserStatusBanned` / `ErrUserBanned`. |
| 创建账号 | Concretely: insert one row into `users_v2`. |
| 落库 | Persisting to a store — Postgres, Redis and MinIO all take the same word. |
| 注销账号 | The user ending their own account. |
| 收藏夹 | User-private notebook folder (`Favourite`); distinct from pin（置顶）. |

Three verbs with distinct jobs:

- **验证** proves ownership or truth — 邮箱验证, 验证码, 验证链接.
- **校验** checks that a value is acceptable — 参数校验, 密码策略校验, 校验旧密码.
- **检查** checks state or permission — 检查锁是否被持有, 检查登录态, 检查账号是否存在.

Type and field names stay English (`Password`); this section governs the Chinese prose around them.

## Conventions when changing code

- **New persistence capability**: define the interface in `domain/<domain>/repository` → implement in `infrastructure/repository` → convert models in `mapper` → add the GORM model in `infrastructure/database/schema` → wire it up in `bootstrap`.
- **List vs PageList naming** (domain `repository` interfaces and infrastructure stores — postgres / cache / etc.; keep names aligned across the two layers):
  - `ListXxx` — fetch multiple rows **without** pagination (no limit/offset/cursor/batch-limit).
  - `PageListXxx` — any fetch bounded by pagination or a batch cap (`Limit`/`Offset`, cursor such as `BeforeSeqNo`+`Limit`, or `start`+`limit`).
  - Pagination params live in `PageListSpec` (and variants like `PageListByStatusSpec` / `PageListByCursorSpec`); do not revive `ListSpec`.
  - Application Handler / `interfaces` Server method names are product-facing and need not use the `PageList` prefix (e.g. `ListNotebooks` may still call `PageListByOwner`).
- **No JOIN in Store**: each Store under `infrastructure/database` queries only its own table (single-table `WHERE` / `IN` are fine; no `JOIN` / `Joins` / cross-table `FROM a, b`). Assemble cross-table results in `infrastructure/repository` (or application) with multiple single-table queries; when filtering by another table's columns, load ids first then `IN`, or denormalize the needed column onto this table (and keep the write path consistent) — never JOIN inside a Store.
- **Every DAO file ships with a test file.** A data-access implementation gets a paired `<file>_test.go` in the same package — `postgres/notebookstore.go` → `notebookstore_test.go`, `cache/redis/suggestion.go` → `suggestion_test.go`, `olap/clickhouse/llmlogstore.go` → `llmlogstore_test.go`. The package's `main_test.go` holds a `TestMain` that builds a throwaway database from the `TEST_GONOTELM_*` env vars through `pkg/testsuite/{sql,redis,clickhouse}`, applies the same goose migrations as `cmd/migrate`, and exposes `testXxxStore` values to the tests; `open_test.go` covers the wiring. Assertions use goconvey (`Convey` / `So`); `Convey` descriptions are written in English, comments stay Chinese.
- **New external component**: register a `Component` constructor in `bootstrap/shared`, then have each `bootstrap/<binary>/` package request only what it needs. Wiring belongs in code, not in config.
- **New config field**: add it to `internal/conf/<binary>.go` and `etc/<binary>.toml.tpl`, with defaults in the `Init()` method; tag must-have fields with `validate:"required"` (checked after decode by `shared.LoadTOML`, format in `internal/conf/shared/validate.go`) and mark sections a binary may leave unconfigured with `validate:"omitempty"`; use a goose migration under `migration/db/postgres18` for schema changes.
- **New artifact kind**: add the Kind and payload in `domain/artifact/entity` → add the pipeline in `application/worker/artifact/<kind>` → register it in `interfaces/entrypoint/worker/artifact` → add it to `ArtifactTaskTypes` in `application/shared/contract`.
- **StoreKey → URL stays in application**: handlers that need a public URL construct `storekey.Resolver` internally via `storekey.New(objectStore)` (do not inject the resolver from API). Prefer returning an app view DTO that already includes the URL (`NotebookOwner.AvatarURL`, `ArtifactView.ContentUrl`, style-preview `PreviewUrl`, etc.); `schema` only maps that view into the HTTP response.
- **Creator vs owner naming**: audit/creator fields are `CreatorId` / DB `creator_id` (sources, artifacts). Notebook/chat ownership stays `OwnerId` / `owner_id`. Do not revive `CreatedBy` or map artifact/source creator columns as `user_id` / `owner_id` in Go models.
- **Actor vs subject userId**: the current login operator (actor) lives only in `ctx` (`pkgcontext.GetUserId`). HTTP application handlers read it themselves — do **not** put the actor on `Command`/`Query` fields, and do **not** have the API layer extract `GetUserId` just to pass it into the handler. Explicit `userId` / `OwnerId` / `CreatorId` parameters mean the **subject** (path/body target, or a domain identity argument such as `AccessService.Resolve(ctx, notebookId, userId)`); application takes the actor from ctx and passes it down. Domain and repository never call `GetUserId`. Non-HTTP entrypoints (MQ / worker / initjob) carry identity in the payload; `WithUserId` on ctx is for logging/trace only, not a substitute for explicit business params.
- Match the surrounding file's comment language (many files carry Chinese comments); for which Chinese word to use, see the Terminology section above.

## Verification

Commands live in `Makefile` and `README.md`; the common ones:

- `make gofmt` to format; `go build ./...` to compile everything.
- `make test` for unit tests. Note it **only runs the packages listed in `TEST_PKGS` in the `Makefile`** (postgres / redis / olap / repository / pkg/initjob / migration). Tests under `domain` and `application` reach CI only after being added to `TEST_PKGS`.
- `make migrate` (equivalent to `cmd/migrate`) migrates the schema, picking each engine by `database.type` / `databaseOlap.type` (`GONOTELM_DB_TYPE`, `GONOTELM_OLAP_DB_TYPE`, default `postgres` + `clickhouse`); `make dev-migrate` migrates the dev middleware stack.
- Lint matches CI: golangci-lint, version pinned in `.github/workflows/ci.yml`.
