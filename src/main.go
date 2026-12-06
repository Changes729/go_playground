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
	go func() {
		if err := http_server(cfg); err != nil {
			log.Fatal(err)
		}
	}()

	// chrome 前端窗口跑在前台，阻塞直到 chrome 退出
	launch_chrome(cfg)
}
