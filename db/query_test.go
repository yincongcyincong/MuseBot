package db

import (
	"database/sql"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yincongcyincong/MuseBot/conf"
)

func TestUserAndRecordQueries(t *testing.T) {
	mem, err := sql.Open("sqlite3", ":memory:")
	require.NoError(t, err)
	mem.SetMaxOpenConns(1)
	defer mem.Close()
	require.NoError(t, initializeSqlite3Table(mem))
	prev, driver := DB, conf.BaseConfInfo.DBType
	DB, conf.BaseConfInfo.DBType = mem, "sqlite3"
	defer func() { DB, conf.BaseConfInfo.DBType = prev, driver }()

	// Future timestamps one hour apart in the same three-hour bucket.
	_, err = mem.Exec(`
 INSERT INTO users (user_id,llm_config,create_time)
 VALUES ('a','{}',4102444800),('a','{}',4102444800),('b','{}',4102448400);
 INSERT INTO records (user_id,question,answer,content,is_deleted,record_type,create_time)
 VALUES ('a','','','',0,0,4102444800),('a','','','',1,1,4102444800),
 ('b','','','',0,2,4102444800),('a','','','',0,2,4102448400);`)
	require.NoError(t, err)

	for _, tc := range []struct {
		user    string
		deleted int
		types   string
		ids     []int64
	}{
		{"", -1, "", []int64{4, 3, 2, 1}},
		{"a", 0, "0, 2", []int64{4, 1}},
		{"", 1, "1", []int64{2}},
		{"b", -1, "0", nil},
	} {
		count, err := GetRecordCount(tc.user, tc.deleted, tc.types)
		require.NoError(t, err)
		require.Equal(t, len(tc.ids), count)
		records, err := GetRecordList(tc.user, 0, 0, tc.deleted, tc.types)
		require.NoError(t, err)
		require.Len(t, records, count)
		for i, id := range tc.ids {
			require.Equal(t, id, records[i].ID)
		}
	}
	records, err := GetRecordList("a", 2, 1, 0, "")
	require.NoError(t, err)
	require.Len(t, records, 1)
	require.EqualValues(t, 1, records[0].ID)

	for user, want := range map[string]int{"": 3, "a": 2, "missing": 0} {
		count, err := GetUserCount(user)
		require.NoError(t, err)
		require.Equal(t, want, count)
		users, err := GetUserByPage(0, 0, user)
		require.NoError(t, err)
		require.Len(t, users, count)
	}
	for _, tc := range []struct {
		days           int
		users, records []DailyStat
	}{
		{3, []DailyStat{{"4102448400", 1}, {"4102444800", 1}}, []DailyStat{{"4102448400", 1}, {"4102444800", 3}}},
		{7, []DailyStat{{"4102444800", 2}}, []DailyStat{{"4102444800", 4}}},
		{8, []DailyStat{{"4102444800", 2}}, []DailyStat{{"4102444800", 4}}},
	} {
		users, err := GetDailyNewUsers(tc.days)
		require.NoError(t, err)
		require.Equal(t, tc.users, users)
		records, err := GetDailyNewRecords(tc.days)
		require.NoError(t, err)
		require.Equal(t, tc.records, records)
	}
}
