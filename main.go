//go:build !libtokenizers

package main

import (
	"os"
	"os/signal"
	"syscall"

	"github.com/yincongcyincong/MuseBot/conf"
	"github.com/yincongcyincong/MuseBot/db"
	"github.com/yincongcyincong/MuseBot/doctor"
	"github.com/yincongcyincong/MuseBot/http"
	"github.com/yincongcyincong/MuseBot/i18n"
	"github.com/yincongcyincong/MuseBot/logger"
	"github.com/yincongcyincong/MuseBot/metrics"
	"github.com/yincongcyincong/MuseBot/rag"
	"github.com/yincongcyincong/MuseBot/register"
	"github.com/yincongcyincong/MuseBot/robot"
	"github.com/yincongcyincong/MuseBot/utils"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "doctor" {
		os.Args = append(os.Args[:1], os.Args[2:]...)
		os.Exit(runDoctor())
	}

	logger.InitLogger()
	conf.InitConf()
	doctor.LogFindings(doctor.Check(doctorInput()))
	i18n.InitI18n()
	db.InitTable()
	db.SyncUserTxtConfig()
	utils.StartMediaRetention(conf.BaseConfInfo.MediaRetentionDays)
	conf.InitTools()
	rag.InitRag()
	http.InitHTTP()
	metrics.RegisterMetrics()
	robot.StartRobot()
	register.InitRegister()
	robot.InitCron()

	sc := make(chan os.Signal, 1)
	signal.Notify(sc, syscall.SIGINT, syscall.SIGTERM, os.Interrupt)
	<-sc
}

func runDoctor() int {
	conf.LoadConf()
	return doctor.Print(os.Stdout, doctor.Check(doctorInput()))
}

func doctorInput() doctor.Input {
	base := conf.BaseConfInfo
	secrets := []string{conf.SavedConfPath(), conf.RuntimeBoundaryPath()}
	if base.DBType == "sqlite3" {
		secrets = append(secrets, base.DBConf)
	}
	return doctor.Input{
		AllowedUsers:    base.AllowedUserIds,
		AllowedGroups:   base.AllowedGroupIds,
		AdminUsers:      base.AdminUserIds,
		TaskAutoApprove: base.TaskAutoApprove,
		Commands:        conf.AllowedCommands(),
		FileRoots:       conf.AllowedPathRoots(),
		HTTPHost:        base.HTTPHost,
		HasClientCA:     base.CaFile != "",
		OpenAIAPIKeys:   base.OpenAIAPIKeys,
		EnableWebhook:   base.EnableWebhook,
		SecretFiles:     secrets,
		LogFiles:        []string{"./log/muse_bot.log"},
	}
}
