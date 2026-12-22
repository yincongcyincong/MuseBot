package robot

import (
	"testing"

	"github.com/robfig/cron/v3"
	"github.com/stretchr/testify/assert"
	"github.com/yincongcyincong/MuseBot/db"
)

func TestAddCronWithoutScheduler(t *testing.T) {
	previous := Cron
	Cron = nil
	t.Cleanup(func() { Cron = previous })

	err := AddCron(&db.Cron{CronSpec: "@every 5s"})
	assert.Error(t, err)
}

func TestAddCronRejectsBadSpec(t *testing.T) {
	previous := Cron
	Cron = cron.New(cron.WithSeconds())
	t.Cleanup(func() { Cron = previous })

	err := AddCron(&db.Cron{CronSpec: "not a cron spec"})
	assert.Error(t, err)
}
