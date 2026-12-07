/** fs 文件服务：把配置指定的文件夹以只读方式通过 GET 暴露出去；隐藏文件是否可见由配置硬性控制 */
package main

import (
	"fmt"
	"html"
	"log"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/gorilla/mux"
)

type fs_handler struct {
	root        string // 对外暴露的文件夹
	prefix      string // URL 前缀，如 /fs
	show_hidden bool   // 配置 fs.show_hidden：false 时隐藏文件完全不可访问，无任何运行时旁路
}

func register_fs(r *mux.Router, t *fs_config) {
	if _, err := os.Stat(t.Root); err != nil {
		log.Printf("警告: fs root %q 不可访问: %v", t.Root, err)
	}
	h := &fs_handler{root: t.Root, prefix: t.Prefix, show_hidden: t.ShowHidden}

	// <prefix>/xxx -> root/xxx，仅允许 GET
	r.PathPrefix(t.Prefix + "/").Handler(http.StripPrefix(t.Prefix, h)).Methods("GET")
	// 访问 <prefix> 时重定向到 <prefix>/，让列表展示根目录
	r.Path(t.Prefix).HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, t.Prefix+"/", http.StatusMovedPermanently)
	}).Methods("GET")
}

func (h *fs_handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// 清洗路径并强制以 "/" 开头，拒绝 ".." 逃逸出 root
	name := path.Clean("/" + r.URL.Path)
	rel := strings.TrimPrefix(name, "/")
	full := filepath.Join(h.root, filepath.FromSlash(rel))

	// show_hidden 关闭时，路径任一段以 "." 开头一律 404（含文件、目录、目录列表），任何请求参数均无效
	if !h.show_hidden && has_hidden_component(rel) {
		http.Error(w, "404 page not found", http.StatusNotFound)
		return
	}

	info, err := os.Stat(full)
	if err != nil {
		http.Error(w, "404 page not found", http.StatusNotFound)
		return
	}

	if info.IsDir() {
		// 无尾斜杠时补上，保证页面内相对链接可用
		if !strings.HasSuffix(r.URL.Path, "/") {
			http.Redirect(w, r, h.prefix+name+"/", http.StatusMovedPermanently)
			return
		}
		h.list_dir(w, r, full, name)
		return
	}

	// 原样返回文件：http.ServeFile 会把 URL 以 /index.html 结尾的请求 301 到 ./（目录索引语义），
	// fs 模式是裸文件服务，改用 ServeContent 绕开该特例（保留 Range/条件请求/Content-Type 推断）
	f, err := os.Open(full)
	if err != nil {
		http.Error(w, "404 page not found", http.StatusNotFound)
		return
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		http.Error(w, "404 page not found", http.StatusNotFound)
		return
	}
	http.ServeContent(w, r, fi.Name(), fi.ModTime(), f)
}

// 渲染目录列表：目录在前、文件在后，各自按文件名排序
func (h *fs_handler) list_dir(w http.ResponseWriter, r *http.Request, dir, name string) {
	rel := strings.TrimPrefix(name, "/")
	entries, err := os.ReadDir(dir)
	if err != nil {
		http.Error(w, "404 page not found", http.StatusNotFound)
		return
	}

	var dirs, files []os.DirEntry
	for _, e := range entries {
		// show_hidden 关闭时过滤 "." 开头的条目
		if !h.show_hidden && strings.HasPrefix(e.Name(), ".") {
			continue
		}
		if e.IsDir() {
			dirs = append(dirs, e)
		} else {
			files = append(files, e)
		}
	}
	// os.ReadDir 本身按文件名排序，目录/文件分区后各自仍有序
	all := make([]os.DirEntry, 0, len(dirs)+len(files))
	all = append(all, dirs...)
	all = append(all, files...)

	var b strings.Builder
	display := strings.TrimSuffix(name, "/")
	if display == "" {
		display = "/"
	}
	b.WriteString("<!DOCTYPE html>\n<html>\n<head>\n<meta charset=\"utf-8\">\n")
	b.WriteString("<title>fs " + html.EscapeString(display) + "</title>\n</head>\n<body>\n")
	b.WriteString("<h2>fs " + html.EscapeString(display) + "</h2>\n")
	b.WriteString("<hr>\n<ul>\n")

	// 父目录链接（根目录除外）
	if rel != "" {
		b.WriteString("<li><a href=\"../\">../</a></li>\n")
	}
	for _, e := range all {
		href := url.PathEscape(e.Name())
		label := html.EscapeString(e.Name())
		if e.IsDir() {
			href += "/"
			label += "/"
		}
		fmt.Fprintf(&b, "<li><a href=\"%s\">%s</a>", href, label)
		info, err := e.Info()
		if err == nil && !e.IsDir() {
			fmt.Fprintf(&b, " &nbsp; %s &nbsp; %s",
				human_size(info.Size()), info.ModTime().Format("2006-01-02 15:04"))
		}
		b.WriteString("</li>\n")
	}
	b.WriteString("</ul>\n</body>\n</html>\n")

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(b.String()))
}

// 路径中任一段以 "." 开头即视为隐藏
func has_hidden_component(rel string) bool {
	for _, part := range strings.Split(rel, "/") {
		if strings.HasPrefix(part, ".") {
			return true
		}
	}
	return false
}

// 人类可读的文件大小
func human_size(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for m := n / unit; m >= unit; m /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(n)/float64(div), "KMGTPE"[exp])
}
