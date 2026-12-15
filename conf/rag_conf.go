package conf

import (
	"flag"

	"github.com/milvus-io/milvus-sdk-go/v2/client"
	"github.com/weaviate/weaviate-go-client/v4/weaviate"
	"github.com/yincongcyincong/langchaingo/embeddings"
	"github.com/yincongcyincong/langchaingo/vectorstores"
)

type RagConf struct {
	EmbeddingType string `json:"embedding_type"`
	// EmbeddingModel overrides the embedder's default model. Empty keeps the
	// provider default: gemini -> gemini-embedding-001, openai -> text-embedding-ada-002.
	// Changing it on an existing collection requires re-importing the knowledge
	// base: vectors from different models (or dimensions) are not comparable.
	EmbeddingModel string `json:"embedding_model"`
	KnowledgePath  string `json:"knowledge_path"`
	VectorDBType   string `json:"vector_db_type"`

	ChromaURL      string `json:"chroma_url"`
	MilvusURL      string `json:"milvus_url"`
	WeaviateURL    string `json:"weaviate_url"`
	WeaviateScheme string `json:"weaviate_scheme"`
	QdrantHost     string `json:"qdrant_host"`
	QdrantPort     int    `json:"qdrant_port"`
	QdrantAPIKey   string `json:"qdrant_api_key"`
	QdrantUseTLS   bool   `json:"qdrant_use_tls"`

	Space string `json:"space"`

	ChunkSize    int `json:"chunk_size"`
	ChunkOverlap int `json:"chunk_overlap"`

	Store          vectorstores.VectorStore `json:"-"`
	Embedder       embeddings.Embedder      `json:"-"`
	MilvusClient   client.Client            `json:"-"`
	WeaviateClient *weaviate.Client         `json:"-"`
}

var (
	RagConfInfo = new(RagConf)

	DefaultSpliter = []string{"\n\n", "\n", " ", ""}
)

func InitRagConf() {
	flag.StringVar(&RagConfInfo.EmbeddingType, "embedding_type", "", "embedding split api: openai gemini ernie")
	flag.StringVar(&RagConfInfo.EmbeddingModel, "embedding_model", "", "embedding model override (gemini default: gemini-embedding-001, openai default: text-embedding-ada-002)")
	flag.StringVar(&RagConfInfo.KnowledgePath, "knowledge_path", GetAbsPath("data/knowledge"), "knowledge")
	flag.StringVar(&RagConfInfo.VectorDBType, "vector_db_type", "milvus", "vector db type: weaviate milvus qdrant")

	flag.StringVar(&RagConfInfo.ChromaURL, "chroma_url", "http://localhost:8000", "chroma url")
	flag.StringVar(&RagConfInfo.MilvusURL, "milvus_url", "http://localhost:19530", "milvus url")
	flag.StringVar(&RagConfInfo.WeaviateURL, "weaviate_url", "localhost:8000", "weaviate url localhost:8000")
	flag.StringVar(&RagConfInfo.WeaviateScheme, "weaviate_scheme", "http", "weaviate scheme: http")
	flag.StringVar(&RagConfInfo.QdrantHost, "qdrant_host", "localhost", "qdrant gRPC host")
	flag.IntVar(&RagConfInfo.QdrantPort, "qdrant_port", 6334, "qdrant gRPC port")
	flag.StringVar(&RagConfInfo.QdrantAPIKey, "qdrant_api_key", "", "qdrant api key")
	flag.BoolVar(&RagConfInfo.QdrantUseTLS, "qdrant_use_tls", false, "use TLS for qdrant gRPC")
	flag.StringVar(&RagConfInfo.Space, "space", "MuseBot", "vector db collection or space")

	flag.IntVar(&RagConfInfo.ChunkSize, "chunk_size", 500, "rag file chunk size")
	flag.IntVar(&RagConfInfo.ChunkOverlap, "chunk_overlap", 50, "rag file chunk overlap")

}

func EnvRagConf() {
	envString(&RagConfInfo.EmbeddingType, "EMBEDDING_TYPE")
	envString(&RagConfInfo.EmbeddingModel, "EMBEDDING_MODEL")
	envString(&RagConfInfo.KnowledgePath, "KNOWLEDGE_PATH")
	envString(&RagConfInfo.VectorDBType, "VECTOR_DB_TYPE")
	envString(&RagConfInfo.ChromaURL, "CHROMA_URL")
	envString(&RagConfInfo.MilvusURL, "MILVUS_URL")
	envString(&RagConfInfo.WeaviateScheme, "WEAVIATE_SCHEME")
	envString(&RagConfInfo.WeaviateURL, "WEAVIATE_URL")
	envString(&RagConfInfo.QdrantHost, "QDRANT_HOST")
	envInt(&RagConfInfo.QdrantPort, "QDRANT_PORT")
	envString(&RagConfInfo.QdrantAPIKey, "QDRANT_API_KEY")
	envBool(&RagConfInfo.QdrantUseTLS, "QDRANT_USE_TLS")
	envString(&RagConfInfo.Space, "SPACE")
	envInt(&RagConfInfo.ChunkSize, "CHUNK_SIZE")
	envInt(&RagConfInfo.ChunkOverlap, "CHUNK_OVERLAP")
}
