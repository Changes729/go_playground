package main

import (
	"flag"
	"log"
)

func main() {
	config_path := flag.String("config", "config.yaml", "yaml 配置文件路径")
	flag.Parse()

	cfg, err := load_config(*config_path)
	if err != nil {
		log.Fatal(err)
	}

	// http(s) 服务跑在后台
	if err := http_server(cfg); err != nil {
		log.Fatal(err)
	}
}
