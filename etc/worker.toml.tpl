deployEnv = "dev"

[database]
type = "${GONOTELM_DB_TYPE:-postgres}"
host = "${GONOTELM_DB_HOST:-127.0.0.1}"
port = ${GONOTELM_DB_PORT:-5432}
user = "${GONOTELM_DB_USER:-postgres}"
password = "${GONOTELM_DB_PASSWORD:-postgres}"
dbName = "${GONOTELM_DB_NAME:-gonotelm}"

[databaseOlap]
type = "${GONOTELM_OLAP_DB_TYPE:-clickhouse}"
host = "${GONOTELM_OLAP_DB_HOST:-127.0.0.1}"
port = ${GONOTELM_OLAP_DB_PORT:-9000}
user = "${GONOTELM_OLAP_DB_USER:-clickhouse}"
password = "${GONOTELM_OLAP_DB_PASSWORD:-clickhouse}"
dbName = "${GONOTELM_OLAP_DB_NAME:-gonotelm}"

[redis]
addrs = ${GONOTELM_REDIS_ADDRS:-['127.0.0.1:7542']}
username = "${GONOTELM_REDIS_USERNAME:-}"
password = "${GONOTELM_REDIS_PASSWORD:-}"

[vectorDb]
type = "milvus"

[vectorDb.milvus]
addr = "${GONOTELM_MILVUS_ADDR:-127.0.0.1:19530}"
username = "${GONOTELM_MILVUS_USERNAME:-}"
password = "${GONOTELM_MILVUS_PASSWORD:-}"
dbName = "${GONOTELM_MILVUS_DB_NAME:-gonotelm}"
dialTimeout = "${GONOTELM_MILVUS_DIAL_TIMEOUT:-10s}"

[storage]
type = "minio"

[storage.minio]
endpoint = "${GONOTELM_MINIO_ENDPOINT:-127.0.0.1:9000}"
accessKey = "${GONOTELM_MINIO_ACCESS_KEY:-minio}"
secretKey = "${GONOTELM_MINIO_SECRET_KEY:-minio}"
bucket = "gonotelm"
region = "${GONOTELM_MINIO_REGION:-us-east-1}"
secure = ${GONOTELM_MINIO_SECURE:-false}
presignExpiry = "${GONOTELM_MINIO_PRESIGN_EXPIRY:-15m}"
presignUploadExpiry = "${GONOTELM_MINIO_PRESIGN_UPLOAD_EXPIRY:-15m}"
publicBucket = "${GONOTELM_PUBLIC_MINIO_BUCKET:-gonotelm-public}"
publicAccessKey = "${GONOTELM_PUBLIC_MINIO_ACCESS_KEY:-}"
publicSecretKey = "${GONOTELM_PUBLIC_MINIO_SECRET_KEY:-}"
publicBaseURL = "${GONOTELM_PUBLIC_MINIO_BASE_URL:-http://127.0.0.1:9000}"

[logging]
level = "${GONOTELM_LOG_LEVEL:-debug}"

[studio.mindmap]
maxRound = ${GONOTELM_STUDIO_MINDMAP_MAX_ROUND:-50}
modelProvider = "${GONOTELM_STUDIO_MINDMAP_PROVIDER:-deepseek}"
model = "${GONOTELM_STUDIO_MINDMAP_MODEL:-deepseek-flash}"

[studio.report]
maxRound = ${GONOTELM_STUDIO_REPORT_MAX_ROUND:-50}
modelProvider = "${GONOTELM_STUDIO_REPORT_PROVIDER:-deepseek}"
model = "${GONOTELM_STUDIO_REPORT_MODEL:-deepseek-flash}"

[studio.infoGraphic]
maxRound = ${GONOTELM_STUDIO_INFOGRAPHIC_MAX_ROUND:-50}
modelProvider = "${GONOTELM_STUDIO_INFOGRAPHIC_PROVIDER:-deepseek}"
model = "${GONOTELM_STUDIO_INFOGRAPHIC_MODEL:-deepseek-flash}"
imageModelProvider = "${GONOTELM_STUDIO_INFOGRAPHIC_IMAGE_MODEL_PROVIDER:-qwen}"
imageModel = "${GONOTELM_STUDIO_INFOGRAPHIC_IMAGE_MODEL:-qwen-image-2.0-pro}"

[studio.audioOverview]
maxRound = ${GONOTELM_STUDIO_AUDIOOVERVIEW_MAX_ROUND:-50}
modelProvider = "${GONOTELM_STUDIO_AUDIOOVERVIEW_PROVIDER:-deepseek}"
model = "${GONOTELM_STUDIO_AUDIOOVERVIEW_MODEL:-deepseek-flash}"
audioModelProvider = "${GONOTELM_STUDIO_AUDIOOVERVIEW_AUDIO_MODEL_PROVIDER:-qwen}"
audioModel = "${GONOTELM_STUDIO_AUDIOOVERVIEW_AUDIO_MODEL:-qwen3-tts-instruct-flash}"
audioSynthConcurrency = ${GONOTELM_STUDIO_AUDIOOVERVIEW_AUDIO_SYNTH_CONCURRENCY:-1}

[studio.flashcard]
maxRound = ${GONOTELM_STUDIO_FLASHCARD_MAX_ROUND:-50}
modelProvider = "${GONOTELM_STUDIO_FLASHCARD_PROVIDER:-deepseek}"
model = "${GONOTELM_STUDIO_FLASHCARD_MODEL:-deepseek-flash}"

[studio.quiz]
maxRound = ${GONOTELM_STUDIO_QUIZ_MAX_ROUND:-50}
modelProvider = "${GONOTELM_STUDIO_QUIZ_PROVIDER:-deepseek}"
model = "${GONOTELM_STUDIO_QUIZ_MODEL:-deepseek-flash}"

[studio.dataTable]
maxRound = ${GONOTELM_STUDIO_DATATABLE_MAX_ROUND:-50}
modelProvider = "${GONOTELM_STUDIO_DATATABLE_PROVIDER:-deepseek}"
model = "${GONOTELM_STUDIO_DATATABLE_MODEL:-deepseek-flash}"

[studio.slides]
maxRound = ${GONOTELM_STUDIO_SLIDES_MAX_ROUND:-50}
modelProvider = "${GONOTELM_STUDIO_SLIDES_PROVIDER:-deepseek}"
generateMaxRound = ${GONOTELM_STUDIO_SLIDES_GENERATE_MAX_ROUND:-100}
model = "${GONOTELM_STUDIO_SLIDES_MODEL:-deepseek-flash}"
sandboxProvider = "${GONOTELM_STUDIO_SLIDES_SANDBOX_PROVIDER:-opensandbox}"

[studio.videoOverview]
maxRound = ${GONOTELM_STUDIO_VIDEOOVERVIEW_MAX_ROUND:-100}
modelProvider = "${GONOTELM_STUDIO_VIDEOOVERVIEW_PROVIDER:-deepseek}"
model = "${GONOTELM_STUDIO_VIDEOOVERVIEW_MODEL:-deepseek-flash}"
generateMaxRound = ${GONOTELM_STUDIO_VIDEOOVERVIEW_GENERATE_MAX_ROUND:-150}
generateSubagentConcurrency = ${GONOTELM_STUDIO_VIDEOOVERVIEW_SUBAGENT_CONCURRENCY:-5}
generateSubagentMaxRound = ${GONOTELM_STUDIO_VIDEOOVERVIEW_SUBAGENT_MAX_ROUND:-40}
sandboxProvider = "${GONOTELM_STUDIO_VIDEOOVERVIEW_SANDBOX_PROVIDER:-opensandbox}"
audioModelProvider = "${GONOTELM_STUDIO_VIDEOOVERVIEW_AUDIO_MODEL_PROVIDER:-qwen}"
audioModel = "${GONOTELM_STUDIO_VIDEOOVERVIEW_AUDIO_MODEL:-qwen3-tts-instruct-flash}"
audioSynthConcurrency = ${GONOTELM_STUDIO_VIDEOOVERVIEW_AUDIO_SYNTH_CONCURRENCY:-1}
sandboxCpu = "${GONOTELM_STUDIO_VIDEOOVERVIEW_SANDBOX_CPU:-2}"
sandboxMemory = "${GONOTELM_STUDIO_VIDEOOVERVIEW_SANDBOX_MEMORY:-4Gi}"

[embedding]
type = "${GONOTELM_EMBEDDING_TYPE:-qwen}"
batchSize = ${GONOTELM_EMBEDDING_BATCH_SIZE:-10}
maxConcurrency = ${GONOTELM_EMBEDDING_MAX_CONCURRENCY:-4}

[embedding.qwen]
apiKey = "${GONOTELM_QWEN_API_KEY:-}"
model = "${GONOTELM_QWEN_EMBEDDING_MODEL:-text-embedding-v4}"
timeout = "${GONOTELM_QWEN_EMBEDDING_TIMEOUT:-30s}"
dimensions = ${GONOTELM_QWEN_EMBEDDING_DIMENSIONS:-1024}

[embedding.openai]
apiKey = "${GONOTELM_OPENAI_API_KEY:-}"
model = "${GONOTELM_OPENAI_MODEL:-text-embedding-3-small}"
timeout = "${GONOTELM_OPENAI_TIMEOUT:-30s}"
encodingFormat = "${GONOTELM_OPENAI_ENCODING_FORMAT:-float}"
dimensions = ${GONOTELM_OPENAI_DIMENSIONS:-1024}
user = "${GONOTELM_OPENAI_USER:-}"
byAzure = ${GONOTELM_OPENAI_BY_AZURE:-false}
baseUrl = "${GONOTELM_OPENAI_BASE_URL:-}"
apiVersion = "${GONOTELM_OPENAI_API_VERSION:-}"

[llmRecord]
# whether over-long recorded LLM input content is truncated before being persisted
truncate = ${GONOTELM_LLM_RECORD_TRUNCATE:-true}

[provider]

[provider.deepseek]
apiKey = "${GONOTELM_DEEPSEEK_API_KEY}"
timeout = "${GONOTELM_DEEPSEEK_TIMEOUT:-5m}"
responseHeaderTimeout = "${GONOTELM_DEEPSEEK_RESPONSE_HEADER_TIMEOUT:-10s}"
baseUrl = "${GONOTELM_DEEPSEEK_BASE_URL:-https://api.deepseek.com}"
defaultModel = "${GONOTELM_DEEPSEEK_MODEL:-deepseek-flash}"
thinkingEnabled = false

[provider.deepseek.models.deepseek-flash]
name = "deepseek-flash"
modalities = {input = ["text", "image"], output = ["text"]}

[provider.deepseek.models.deepseek-v4-pro]
name = "deepseek-v4-pro"
modalities = {input = ["text"], output = ["text"]}

[provider.openai]
apiKey = "${GONOTELM_OPENAI_API_KEY:-}"
baseUrl = "${GONOTELM_OPENAI_BASE_URL:-https://api.openai.com/v1}"
defaultModel = "${GONOTELM_OPENAI_MODEL:-gpt-4o-mini}"
timeout = "${GONOTELM_OPENAI_TIMEOUT:-5m}"
responseHeaderTimeout = "${GONOTELM_OPENAI_RESPONSE_HEADER_TIMEOUT:-10s}"
temperature = ${GONOTELM_OPENAI_TEMPERATURE:-1.0}
reasoningEffort = "${GONOTELM_OPENAI_REASONING_EFFORT:-}"

[provider.qwen]
apiKey = "${GONOTELM_QWEN_API_KEY:-}"
baseUrl = "${GONOTELM_QWEN_BASE_URL:-https://dashscope.aliyuncs.com/compatible-mode/v1}"
defaultModel = "${GONOTELM_QWEN_MODEL:-glm-5.1}"
timeout = "${GONOTELM_QWEN_TIMEOUT:-5m}"
responseHeaderTimeout = "${GONOTELM_QWEN_RESPONSE_HEADER_TIMEOUT:-10s}"
temperature = ${GONOTELM_QWEN_TEMPERATURE:-1.0}
topP = ${GONOTELM_QWEN_TOP_P:-1.0}
enableThinking = ${GONOTELM_QWEN_ENABLE_THINKING:-false}

[provider.qwen.models."qwen3.8-flash"]
name = "qwen3.8-flash"
modalities = {input = ["text", "image"], output = ["text"]}

[provider.qwen.models."qwen3.8-max"]
name = "qwen3.8-max"
modalities = {input = ["text", "image"], output = ["text"]}

[provider.qwen.models."qwen3.7-max"]
name = "qwen3.7-max"
modalities = {input = ["text"], output = ["text"]}

[provider.qwen.models."qwen3.7-plus"]
name = "qwen3.7-plus"
modalities = {input = ["text", "image"], output = ["text"]}

[provider.qwen.models."qwen3.7-flash"]
name = "qwen3.7-flash"
modalities = {input = ["text", "image"], output = ["text"]}

[provider.qwen.models."qwen3.6-flash"]
name = "qwen3.6-flash"
modalities = {input = ["text", "image"], output = ["text"]}

[provider.qwen.models."qwen3.6-max"]
name = "qwen3.6-flash"
modalities = {input = ["text"], output = ["text"]}

[provider.qwen.models."qwen3.6-plus"]
name = "qwen3.6-flash"
modalities = {input = ["text", "image"], output = ["text"]}

[provider.agnes]
apiKey = "${GONOTELM_AGNES_API_KEY:-}"
baseUrl = "${GONOTELM_AGNES_BASE_URL:-https://apihub.agnes-ai.com/v1}"
defaultModel = "${GONOTELM_AGNES_MODEL:-agnes-2.5-flash}"
timeout = "${GONOTELM_AGNES_TIMEOUT:-5m}"
responseHeaderTimeout = "${GONOTELM_AGNES_RESPONSE_HEADER_TIMEOUT:-10s}"
temperature = ${GONOTELM_AGNES_TEMPERATURE:-1.0}
topP = ${GONOTELM_AGNES_TOP_P:-1.0}

[provider.agnes.models."agnes-2.5-flash"]
name = "agnes-2.5-flash"
modalities = {input = ["text", "image"], output = ["text"]}

[text2image.qwen]
apiKey = "${GONOTELM_QWEN_API_KEY:-}"
baseUrl = "${GONOTELM_TEXT2IMAGE_QWEN_BASE_URL:-https://dashscope.aliyuncs.com/api/v1/services/aigc/multimodal-generation/generation}"
model = "${GONOTELM_TEXT2IMAGE_QWEN_MODEL:-qwen-image-2.0-pro}"
timeout = "${GONOTELM_TEXT2IMAGE_QWEN_TIMEOUT:-10m}"

[text2image.agnes]
apiKey = "${GONOTELM_AGNES_API_KEY:-}"
baseUrl = "${GONOTELM_TEXT2IMAGE_AGNES_BASE_URL:-https://apihub.agnes-ai.com/v1/images/generations}"
model = "${GONOTELM_TEXT2IMAGE_AGNES_MODEL:-agnes-image-2.1-flash}"
timeout = "${GONOTELM_TEXT2IMAGE_AGNES_TIMEOUT:-10m}"

[text2audio.qwen]
apiKey = "${GONOTELM_QWEN_API_KEY:-}"
baseUrl = "${GONOTELM_TEXT2AUDIO_QWEN_BASE_URL:-https://dashscope.aliyuncs.com/api/v1/services/aigc/multimodal-generation/generation}"
model = "${GONOTELM_TEXT2AUDIO_QWEN_MODEL:-qwen3-tts-flash}"
timeout = "${GONOTELM_TEXT2AUDIO_QWEN_TIMEOUT:-10m}"

[text2audio.mimo]
apiKey = "${GONOTELM_MIMO_API_KEY:-}"
baseUrl = "${GONOTELM_TEXT2AUDIO_MIMO_BASE_URL:-https://api.xiaomimimo.com/v1/chat/completions}"
model = "${GONOTELM_TEXT2AUDIO_MIMO_MODEL:-}"
timeout = "${GONOTELM_TEXT2AUDIO_MIMO_TIMEOUT:-10m}"

[text2audio.minimax]
apiKey = "${GONOTELM_MINIMAX_API_KEY:-}"
baseUrl = "${GONOTELM_TEXT2AUDIO_MINIMAX_BASE_URL:-https://api.minimaxi.com/v1/t2a_v2}"
model = "${GONOTELM_TEXT2AUDIO_MINIMAX_MODEL:-}"
timeout = "${GONOTELM_TEXT2AUDIO_MINIMAX_TIMEOUT:-10m}"

[flow]
addr        = "${GONOTELM_FLOW_ADDR:-localhost:7091}"
namespace   = "${GONOTELM_FLOW_NAMESPACE:-gonotelm}"
apiKey      = "${GONOTELM_FLOW_API_KEY:-}"
maxRetry    = ${GONOTELM_FLOW_MAX_RETRY:-3}
dialTimeout = "${GONOTELM_FLOW_DIAL_TIMEOUT:-5s}"

[sandbox.opensandbox]
endpoint = "${GONOTELM_SANDBOX_ENDPOINT:-http://localhost:23080}"
apiKey = "${GONOTELM_SANDBOX_API_KEY:-123456}"
timeout = "${GONOTELM_SANDBOX_TIMEOUT:-30s}"
image = "${GONOTELM_SANDBOX_IMAGE:-ghcr.io/gonotelm-lab/opensandbox-amd64:v0.0.1}"

[worker]
maxConcurrency  = ${GONOTELM_WORKER_MAX_CONCURRENCY:-4}
heartbeat       = "${GONOTELM_WORKER_HEARTBEAT:-5s}"
agentVerbose    = ${GONOTELM_WORKER_AGENT_VERBOSE:-false}

[otelTrace]
name = "worker"
endpoint = "${OTEL_TRACE_ENDPOINT:-127.0.0.1:4317}"
exporter = "grpc"

[sourceSearch.fastResearch]
maxRound = ${GONOTELM_SOURCE_SEARCH_FAST_RESEARCH_MAX_ROUND:-20}
modelProvider = "${GONOTELM_SOURCE_SEARCH_FAST_RESEARCH_PROVIDER:-deepseek}"
model = "${GONOTELM_SOURCE_SEARCH_FAST_RESEARCH_MODEL:-deepseek-flash}"

[webSearch]
type = "tavily"

[webSearch.tavily]
host = "${GONOTELM_WORKER_WEBSEARCH_TAVILY_HOST:-https://api.tavily.com}"
apiKey = "${GONOTELM_WORKER_WEBSEARCH_TAVILY_API_KEY:-}"
