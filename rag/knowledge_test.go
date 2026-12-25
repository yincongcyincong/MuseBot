package rag

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yincongcyincong/MuseBot/conf"
	"github.com/yincongcyincong/MuseBot/db"
	"github.com/yincongcyincong/MuseBot/utils"
)

func setupKnowledgeBase(t *testing.T) (string, *sql.DB) {
	t.Helper()
	dir := t.TempDir()
	mem, err := sql.Open("sqlite3", ":memory:")
	require.NoError(t, err)
	t.Cleanup(func() { mem.Close() })
	mem.SetMaxOpenConns(1)
	_, err = mem.Exec(`CREATE TABLE rag_files(id INTEGER PRIMARY KEY, file_name TEXT, file_md5 TEXT, update_time INTEGER, create_time INTEGER, vector_id TEXT, from_bot TEXT, is_deleted INTEGER DEFAULT 0)`)
	require.NoError(t, err)
	oldDB, oldConf := db.DB, conf.RagConfInfo
	t.Cleanup(func() { db.DB, conf.RagConfInfo = oldDB, oldConf })
	db.DB = mem
	conf.RagConfInfo = &conf.RagConf{KnowledgePath: dir, ChunkSize: 512, ChunkOverlap: 10}
	return dir, mem
}

func TestKnowledgeBaseFileDispatch(t *testing.T) {
	dir, mem := setupKnowledgeBase(t)
	for name, content := range map[string]string{
		"a.TxT":       "alpha",
		"b.csv":       "name,age\nalice,30\n",
		"c.PDF":       "broken file",
		"d.HTML":      "<html><body><p>delta</p></body></html>",
		"e.md":        "# epsilon",
		"ignored.htm": "ignored html",
		"same.txt":    "alpha",
	} {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(content), 0600))
	}
	require.NoError(t, os.Mkdir(filepath.Join(dir, "folder.txt"), 0700))
	docs, err := handleKnowledgeBase(t.Context())
	require.NoError(t, err)
	require.Len(t, docs, 4)
	for i, tc := range []struct{ name, content string }{{"a.TxT", "alpha"}, {"b.csv", "alice"}, {"d.HTML", "delta"}, {"e.md", "epsilon"}} {
		hash, err := utils.FileToMd5(filepath.Join(dir, tc.name))
		require.NoError(t, err)
		require.Equal(t, tc.name, docs[i].Metadata["file_name"])
		require.Equal(t, hash, docs[i].Metadata["file_md5"])
		require.Contains(t, docs[i].PageContent, tc.content)
	}
	var names []string
	rows, err := mem.Query("SELECT file_name FROM rag_files ORDER BY id")
	require.NoError(t, err)
	defer rows.Close()
	for rows.Next() {
		var name string
		require.NoError(t, rows.Scan(&name))
		names = append(names, name)
	}
	require.NoError(t, rows.Err())
	require.Equal(t, []string{"a.TxT", "b.csv", "c.PDF", "d.HTML", "e.md"}, names)
	docs, err = handleKnowledgeBase(t.Context())
	require.NoError(t, err)
	require.Empty(t, docs)
}
