package rag

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
	"github.com/qdrant/go-client/qdrant"
	"github.com/stretchr/testify/require"
	"github.com/yincongcyincong/MuseBot/conf"
	"github.com/yincongcyincong/MuseBot/db"
	"github.com/yincongcyincong/langchaingo/schema"
	"github.com/yincongcyincong/langchaingo/vectorstores"
	"gopkg.in/fsnotify.v1"
)

type fixedEmbedding struct {
	vectors [][]float32
	query   []float32
}

func (f fixedEmbedding) EmbedDocuments(context.Context, []string) ([][]float32, error) {
	return f.vectors, nil
}
func (f fixedEmbedding) EmbedQuery(context.Context, string) ([]float32, error) { return f.query, nil }

// Capture requests at the Qdrant client boundary without running a server.
type recordingQdrant struct {
	qdrantClient
	upserts []*qdrant.UpsertPoints
	deletes []*qdrant.DeletePoints
	search  *qdrant.QueryPoints
	results []*qdrant.ScoredPoint
	err     error
}

func (c *recordingQdrant) Upsert(_ context.Context, req *qdrant.UpsertPoints) (*qdrant.UpdateResult, error) {
	c.upserts = append(c.upserts, req)
	return nil, c.err
}
func (c *recordingQdrant) Delete(_ context.Context, req *qdrant.DeletePoints) (*qdrant.UpdateResult, error) {
	c.deletes = append(c.deletes, req)
	return nil, c.err
}
func (c *recordingQdrant) Query(_ context.Context, req *qdrant.QueryPoints) ([]*qdrant.ScoredPoint, error) {
	c.search = req
	return c.results, c.err
}

func TestKnowledgeFileRetryAndDelete(t *testing.T) {
	dir, _ := setupKnowledgeBase(t)
	client := &recordingQdrant{}
	conf.RagConfInfo.VectorDBType = "qdrant"
	conf.RagConfInfo.Store = &QdrantStore{client: client, collectionName: "notes", embedder: fixedEmbedding{vectors: [][]float32{{1, 2}}}}
	event := fsnotify.Event{Name: filepath.Join(dir, "guide.txt"), Op: fsnotify.Create}
	require.NoError(t, os.WriteFile(event.Name, []byte("train timetable"), 0600))
	active := func() []*db.RagFiles {
		files, err := db.GetRagFileByFileName("guide.txt")
		require.NoError(t, err)
		return files
	}
	unavailable := errors.New("vector store offline")
	client.err = unavailable
	InsertDoc(t.Context(), event)
	require.Len(t, client.upserts, 1)
	require.Empty(t, active(), "failed writes must not block a retry of the same file")

	client.err = nil
	InsertDoc(t.Context(), event)
	InsertDoc(t.Context(), event)
	require.Len(t, client.upserts, 2, "duplicate notifications must not re-index unchanged content")
	request := client.upserts[1]
	require.Equal(t, "notes", request.GetCollectionName())
	require.True(t, request.GetWait())
	require.Len(t, request.Points, 1)
	point := request.Points[0]
	files := active()
	require.Len(t, files, 1)
	id := files[0].VectorId
	require.NoError(t, uuid.Validate(id))
	require.Equal(t, id, point.Id.GetUuid())
	require.Equal(t, "train timetable", point.Payload["content"].GetStringValue())
	require.Equal(t, "guide.txt", point.Payload["file_name"].GetStringValue())
	require.Equal(t, files[0].FileMd5, point.Payload["file_md5"].GetStringValue())

	require.NoError(t, os.Remove(event.Name))
	event.Op = fsnotify.Remove
	client.err = unavailable
	DeleteDoc(t.Context(), event)
	require.Len(t, active(), 1, "keep the ID when remote deletion fails")
	client.err = nil
	DeleteDoc(t.Context(), event)
	DeleteDoc(t.Context(), event)
	require.Empty(t, active())
	require.Len(t, client.deletes, 2)
	for _, req := range client.deletes {
		require.Equal(t, "notes", req.CollectionName)
		require.True(t, req.GetWait())
		ids := req.Points.GetPoints().Ids
		require.Len(t, ids, 1)
		require.Equal(t, id, ids[0].GetUuid())
	}
}

func TestQdrantSearchAndBuildContext(t *testing.T) {
	old := conf.RagConfInfo
	t.Cleanup(func() { conf.RagConfInfo = old })
	client := &recordingQdrant{results: []*qdrant.ScoredPoint{
		{Score: 0.9, Payload: qdrant.NewValueMap(map[string]any{"content": "first", "file_name": "guide.txt"})},
		{Score: 0.8, Payload: qdrant.NewValueMap(map[string]any{"content": "second"})},
	}}
	store := &QdrantStore{client: client, collectionName: "notes", embedder: fixedEmbedding{query: []float32{1, 2}}}
	conf.RagConfInfo = &conf.RagConf{Store: store}
	filter := &qdrant.Filter{}
	docs, err := store.SimilaritySearch(t.Context(), "query", 2, vectorstores.WithScoreThreshold(0.75), vectorstores.WithFilters(filter))
	require.NoError(t, err)
	require.Equal(t, []schema.Document{
		{PageContent: "first", Score: 0.9, Metadata: map[string]any{"file_name": "guide.txt"}},
		{PageContent: "second", Score: 0.8, Metadata: map[string]any{}},
	}, docs)
	require.Equal(t, "notes", client.search.CollectionName)
	require.Equal(t, float32(0.75), client.search.GetScoreThreshold())
	require.EqualValues(t, 2, client.search.GetLimit())
	require.NotNil(t, client.search.Filter)
	require.True(t, client.search.GetWithPayload().GetEnable())
	require.Equal(t, "first\n\nsecond", BuildContext(t.Context(), "query"))
	require.EqualValues(t, 3, client.search.GetLimit())
	require.Nil(t, client.search.ScoreThreshold)
	client.err = errors.New("offline")
	require.Empty(t, BuildContext(t.Context(), "query"))
}

func TestQdrantRejectsInvalidBatches(t *testing.T) {
	client := &recordingQdrant{}
	store := &QdrantStore{client: client, embedder: fixedEmbedding{query: []float32{1}}}
	for _, tc := range []struct {
		vectors  [][]float32
		metadata map[string]any
		want     string
	}{
		{nil, nil, "0 vectors for 2 documents"},
		{[][]float32{{1}, nil}, nil, "empty vector"},
		{[][]float32{{1}, {2}}, map[string]any{"page": 3}, "must be a string"},
	} {
		docs := []schema.Document{{PageContent: "first"}, {PageContent: "second", Metadata: tc.metadata}}
		_, err := store.AddDocuments(t.Context(), docs, vectorstores.WithEmbedder(fixedEmbedding{vectors: tc.vectors}))
		require.ErrorContains(t, err, tc.want)
	}
	require.Empty(t, client.upserts)
	id := uuid.NewString()
	require.Error(t, store.Delete(t.Context(), []string{id, "bad-id"}))
	require.Empty(t, client.deletes)
	require.NoError(t, store.Delete(t.Context(), []string{id, "", " " + id + " "}))
	require.Len(t, client.deletes, 1)
	require.Len(t, client.deletes[0].Points.GetPoints().Ids, 1)
	for _, opt := range []vectorstores.Option{vectorstores.WithScoreThreshold(-1), vectorstores.WithScoreThreshold(1.1), vectorstores.WithFilters("invalid")} {
		_, err := store.SimilaritySearch(t.Context(), "query", 2, opt)
		require.Error(t, err)
	}
	require.Nil(t, client.search)
}
