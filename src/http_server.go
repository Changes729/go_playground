/** 主要负责 http(s) 端口与路由 */
package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/handlers"
	"github.com/gorilla/mux"
)

func http_server(cfg *config) error {
	r := mux.NewRouter()

	// 首页：简单的服务信息
	r.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "fs_server listening on :%d\nfs root %q served at %s\n", cfg.Port, cfg.FS.Root, cfg.base_url())
	}).Methods("GET")

	// fs 文件服务
	register_fs(r, cfg)

	addr := fmt.Sprintf(":%d", cfg.Port)
	if cfg.TLS.Enable {
		log.Printf("https server listening on %s (fs at %s)", addr, cfg.FS.Prefix)
		return http.ListenAndServeTLS(addr, cfg.TLS.Cert, cfg.TLS.Key, handlers.CORS()(r))
	}

	log.Printf("http server listening on %s (fs at %s)", addr, cfg.FS.Prefix)
	return http.ListenAndServe(addr, handlers.CORS()(r))
}
