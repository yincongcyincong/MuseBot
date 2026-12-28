package db

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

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
