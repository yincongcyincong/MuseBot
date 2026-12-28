package db

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestAddMissingColumnsUpgradesOldSqliteTables(t *testing.T) {
	old, err := sql.Open("sqlite3", ":memory:")
	require.NoError(t, err)
	defer old.Close()
	old.SetMaxOpenConns(1)
	_, err = old.Exec(`CREATE TABLE users (id INTEGER PRIMARY KEY, user_id TEXT, token INTEGER NOT NULL DEFAULT 0);
		CREATE TABLE records (id INTEGER PRIMARY KEY, user_id TEXT, token INTEGER NOT NULL DEFAULT 0);
		INSERT INTO users (user_id, token) VALUES ('legacy', 42);`)
	require.NoError(t, err)

	require.NoError(t, addMissingColumns(old, "sqlite3"))
	require.NoError(t, addMissingColumns(old, "sqlite3"))

	var token, prompt, completion int
	require.NoError(t, old.QueryRow(`SELECT token, prompt_token, completion_token FROM users WHERE user_id = 'legacy'`).Scan(&token, &prompt, &completion))
	require.Equal(t, []int{42, 0, 0}, []int{token, prompt, completion})
	for _, column := range []string{"prompt_token", "completion_token"} {
		exists, err := columnExists(old, "sqlite3", "records", column)
		require.NoError(t, err)
		require.True(t, exists, column)
	}
}

func TestTokenUsageIsStoredSeparately(t *testing.T) {
	userID := "token-usage-split"
	_, err := InsertUser(userID, "{}")
	require.NoError(t, err)
	start := time.Now().Unix() - 1

	id, err := InsertRecordInfo(context.Background(), &Record{UserId: userID, Question: "q", Token: 10, PromptToken: 7, CompletionToken: 3})
	require.NoError(t, err)
	require.NoError(t, UpdateRecordInfo(&Record{ID: id, UserId: userID, Answer: "a", Token: 5, PromptToken: 4, CompletionToken: 1}))
	require.NoError(t, AddToken(userID, 2))

	user, err := GetUserByID(userID)
	require.NoError(t, err)
	require.Equal(t, []int{17, 11, 4}, []int{user.Token, user.PromptToken, user.CompletionToken})

	users, err := GetUserByPage(1, 10, userID)
	require.NoError(t, err)
	require.Len(t, users, 1)
	require.Equal(t, []int{17, 11, 4}, []int{users[0].Token, users[0].PromptToken, users[0].CompletionToken})

	records, err := GetRecordList(userID, 1, 10, -1, "")
	require.NoError(t, err)
	require.Len(t, records, 1)
	require.Equal(t, []int{15, 11, 4}, []int{records[0].Token, records[0].PromptToken, records[0].CompletionToken})

	usage, err := GetTokenByUserIdAndTime(userID, start, time.Now().Unix()+1)
	require.NoError(t, err)
	require.Equal(t, TokenUsage{Total: 15, Prompt: 11, Completion: 4}, usage)

	empty, err := GetTokenByUserIdAndTime("token-usage-nobody", start, time.Now().Unix()+1)
	require.NoError(t, err)
	require.Equal(t, TokenUsage{}, empty)
}
