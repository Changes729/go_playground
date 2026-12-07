/** 主要负责 http(s) 端口与路由 */
package main

import (
	"fmt"
	"log"
	"net/http"
	"sort"

	"github.com/gorilla/handlers"
	"github.com/gorilla/mux"
)

// fs/web 合并后的待注册路由
type route_entry struct {
	prefix string
	fs     *fs_config
	web    *web_config
}

func http_server(cfg *config) error {
	r := mux.NewRouter()

	// fs/web 合并后按 prefix 降序注册：mux 按注册顺序匹配，长前缀（更具体）先注册，
	// 防止嵌套前缀的路径被短前缀覆盖；"/" catch-all 天然落在最后
	entries := make([]route_entry, 0, len(cfg.FS)+len(cfg.Web))
	for i := range cfg.FS {
		entries = append(entries, route_entry{prefix: cfg.FS[i].Prefix, fs: &cfg.FS[i]})
	}
	for i := range cfg.Web {
		entries = append(entries, route_entry{prefix: cfg.Web[i].Prefix, web: &cfg.Web[i]})
	}
	sort.Slice(entries, func(a, b int) bool { return entries[a].prefix > entries[b].prefix })

	for _, e := range entries {
		if e.fs != nil {
			register_fs(r, e.fs)
		} else {
			register_web(r, e.web)
		}
	}

	// 启动日志：列出全部映射
	for i := range cfg.FS {
		log.Printf("fs %s -> %q (show_hidden=%v)", cfg.FS[i].Prefix, cfg.FS[i].Root, cfg.FS[i].ShowHidden)
	}
	for i := range cfg.Web {
		log.Printf("web %s -> %q", cfg.Web[i].Prefix, cfg.Web[i].Root)
	}

	addr := fmt.Sprintf(":%d", cfg.Port)
	if cfg.TLS.Enable {
		log.Printf("https server listening on %s", addr)
		return http.ListenAndServeTLS(addr, cfg.TLS.Cert, cfg.TLS.Key, handlers.CORS()(r))
	}

	log.Printf("http server listening on %s", addr)
	return http.ListenAndServe(addr, handlers.CORS()(r))
}
