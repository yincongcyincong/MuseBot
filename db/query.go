package db

import (
	"fmt"

	"github.com/yincongcyincong/MuseBot/conf"
)

func pageBounds(page, size int) (limit, offset int) {
	if size < 1 {
		size = 10
	}
	return size, (max(page, 1) - 1) * size
}

func GetDailyNewUsers(days int) ([]DailyStat, error) {
	return dailyStats(days, "COUNT(DISTINCT user_id) AS new_count FROM users")
}

func GetDailyNewRecords(days int) ([]DailyStat, error) {
	return dailyStats(days, "COUNT(*) AS new_count FROM records")
}

// aggregate is a fixed SQL fragment supplied by the two queries above.
func dailyStats(days int, aggregate string) ([]DailyStat, error) {
	interval := 86400
	switch {
	case days <= 3:
		interval = 3600
	case days <= 7:
		interval = 3 * 3600
	}
	var bucket, cutoff string
	switch conf.BaseConfInfo.DBType {
	case "mysql":
		bucket = "FLOOR(create_time / ?) * ?"
		cutoff = "UNIX_TIMESTAMP(DATE_SUB(NOW(), INTERVAL ? DAY))"
	case "sqlite3":
		bucket = "(create_time / ?) * ?"
		cutoff = "strftime('%s', date('now', ? || ' days'))"
		days = -days
	default:
		return nil, fmt.Errorf("unsupported DBType: %s", conf.BaseConfInfo.DBType)
	}
	query := "SELECT " + bucket + " AS time_group, " + aggregate +
		" WHERE create_time >= " + cutoff + " GROUP BY time_group ORDER BY time_group DESC"
	rows, err := DB.Query(query, interval, interval, days)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var stats []DailyStat
	for rows.Next() {
		var stat DailyStat
		if err := rows.Scan(&stat.Date, &stat.NewCount); err != nil {
			return nil, err
		}
		stats = append(stats, stat)
	}
	return stats, nil
}
