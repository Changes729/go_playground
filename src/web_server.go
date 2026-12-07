/** web 静态文件服务：prefix -> root，文件存在则返回；未命中一律通配符兜底到站点入口 index.html（/ 挂载点），默认由前端接管 */
package main

import (
	"log"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/gorilla/mux"
)

type web_handler struct {
	root   string // web 静态文件根目录
	prefix string // URL 前缀，如 /web
}

func register_web(r *mux.Router, t *web_config) {
	if _, err := os.Stat(t.Root); err != nil {
		log.Printf("警告: web root %q 不可访问: %v", t.Root, err)
	}
	h := &web_handler{root: t.Root, prefix: t.Prefix}

	if t.Prefix == "/" {
		// prefix 为 "/" 时接管全站根路径；降序注册下 "/" 天然排在所有前缀之后
		r.PathPrefix("/").Handler(h).Methods("GET")
		return
	}

	// <prefix>/xxx -> root/xxx，仅允许 GET
	r.PathPrefix(t.Prefix + "/").Handler(http.StripPrefix(t.Prefix, h)).Methods("GET")
	// 访问 <prefix> 时重定向到 <prefix>/
	r.Path(t.Prefix).HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, t.Prefix+"/", http.StatusMovedPermanently)
	}).Methods("GET")
}

// 目录无尾斜杠重定向用的公开前缀；prefix 为 "/" 时空串，避免拼出 "//"
func (h *web_handler) redirect_base() string {
	if h.prefix == "/" {
		return ""
	}
	return h.prefix
}

func (h *web_handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// 清洗路径并强制以 "/" 开头，拒绝 ".." 逃逸出 root
	name := path.Clean("/" + r.URL.Path)
	rel := strings.TrimPrefix(name, "/")
	full := filepath.Join(h.root, filepath.FromSlash(rel))

	info, err := os.Stat(full)
	if err == nil && info.IsDir() {
		// 目录请求补尾斜杠，保证页面内相对资源链接可用
		if !strings.HasSuffix(r.URL.Path, "/") {
			http.Redirect(w, r, h.redirect_base()+name+"/", http.StatusMovedPermanently)
			return
		}
		// 目录按约定回退目录内 index.html
		full = filepath.Join(full, "index.html")
	}

	// 命中文件则返回；未命中一律通配符兜底到站点入口 index.html（/ 挂载点），默认由前端接管处理
	if h.serve_file(w, r, full) {
		return
	}
	if h.serve_file(w, r, filepath.Join(h.root, "index.html")) {
		return
	}
	http.NotFound(w, r)
}

// 文件存在则返回并报告 true
func (h *web_handler) serve_file(w http.ResponseWriter, r *http.Request, path string) bool {
	if _, err := os.Stat(path); err != nil {
		return false
	}
	http.ServeFile(w, r, path)
	return true
}
