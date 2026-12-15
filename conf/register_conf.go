package conf

import (
	"flag"
	"os"
	"strings"
)

type RegisterConf struct {
	Type         string   `json:"type"`
	EtcdURLs     []string `json:"etcd_url"`
	EtcdUsername string   `json:"etcd_username"`
	EtcdPassword string   `json:"etcd_password"`

	etcdURLs string
}

var (
	RegisterConfInfo = new(RegisterConf)
)

func InitRegisterConf() {
	flag.StringVar(&RegisterConfInfo.Type, "register_type", "", "register type: etcd")
	flag.StringVar(&RegisterConfInfo.etcdURLs, "etcd_urls", "http://127.0.0.1:2379", "etcd urls")
	flag.StringVar(&RegisterConfInfo.EtcdUsername, "etcd_username", "", "etcd username")
	flag.StringVar(&RegisterConfInfo.EtcdPassword, "etcd_password", "", "etcd password")

}

func EnvRegisterConf() {
	envString(&RegisterConfInfo.Type, "REGISTER_TYPE")

	if value := os.Getenv("ETCD_URLS"); value != "" {
		RegisterConfInfo.EtcdURLs = strings.Split(value, ",")
	}
	envString(&RegisterConfInfo.EtcdUsername, "ETCD_USERNAME")
	envString(&RegisterConfInfo.EtcdPassword, "ETCD_PASSWORD")

	if RegisterConfInfo.Type == "etcd" {
		RegisterConfInfo.EtcdURLs = strings.Split(RegisterConfInfo.etcdURLs, ",")
	}
}
