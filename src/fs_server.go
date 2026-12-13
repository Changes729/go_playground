// fs 文件服务：把配置指定的文件夹以只读方式通过 GET 暴露出去；隐藏文件是否可见由配置硬性控制
// 两种呈现模式：fs（缺省）目录列表渲染 HTML；fs-api 目录列表返回 JSON，列表引擎由 mode 决定：
//   ripgrep（缺省）进程调用 rg --files 递归列出全部文件；fs 沿用 os.ReadDir 单层目录列表
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
)

// fs-api 目录列表引擎（配置项 fs_api.mode）
const (
	mode_fs      = "fs"      // os.ReadDir 单层目录列表：目录在前带 "/"、文件在后，各按名排序
	mode_ripgrep = "ripgrep" // 进程调用 rg --files 递归列出全部文件（缺省）
)

// URL 参数 max 的缺省值：限制列表输出条数；显式 max=0 表示不限制
const default_max = 16

type fs_handler struct {
	root        string // 对外暴露的文件夹
	prefix      string // URL 前缀，如 /fs 或 /fs-api
	show_hidden bool   // 配置 show_hidden：false 时隐藏文件完全不可访问，无任何运行时旁路
	api         bool   // fs-api 模式：目录列表返回 JSON 路径数组
	mode        string // fs-api 列表引擎：ripgrep（递归进程调用，支持 POST 通配）或 fs（单层 ReadDir）
}

// fs 文件服务：HTML 目录列表 + 只读下载，仅 GET
func register_fs(r *mux.Router, t *fs_config) {
	if _, err := os.Stat(t.Root); err != nil {
		log.Printf("警告: fs root %q 不可访问: %v", t.Root, err)
	}
	h := &fs_handler{root: t.Root, prefix: t.Prefix, show_hidden: t.ShowHidden}

	// <prefix>/xxx -> root/xxx
	r.PathPrefix(t.Prefix + "/").Handler(http.StripPrefix(t.Prefix, h)).Methods("GET")
	redirect_prefix(r, t.Prefix, "GET")
}

// fs-api 文件服务：JSON 目录列表（mode 引擎）；ripgrep 引擎额外接受 POST，body 提供 rg -g 通配模式
func register_fs_api(r *mux.Router, t *fs_api_config) {
	if _, err := os.Stat(t.Root); err != nil {
		log.Printf("警告: fs-api root %q 不可访问: %v", t.Root, err)
	}
	h := &fs_handler{root: t.Root, prefix: t.Prefix, show_hidden: t.ShowHidden, api: true, mode: t.Mode}

	methods := []string{"GET"}
	if t.Mode == mode_ripgrep {
		methods = append(methods, "POST")
	}

	// <prefix>/xxx -> root/xxx
	r.PathPrefix(t.Prefix + "/").Handler(http.StripPrefix(t.Prefix, h)).Methods(methods...)
	redirect_prefix(r, t.Prefix, methods...)
}

// 访问无尾斜杠的 <prefix> 时重定向到 <prefix>/，让列表展示根目录；POST 用 308 保持方法
func redirect_prefix(r *mux.Router, prefix string, methods ...string) {
	r.Path(prefix).HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		code := http.StatusMovedPermanently
		if r.Method == http.MethodPost {
			code = http.StatusPermanentRedirect
		}
		http.Redirect(w, r, prefix+"/", code)
	}).Methods(methods...)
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
			code := http.StatusMovedPermanently
			if h.api && r.Method == http.MethodPost {
				code = http.StatusPermanentRedirect // 308，保持 POST 方法
			}
			http.Redirect(w, r, h.prefix+name+"/", code)
			return
		}
		if h.api {
			// fs-api：按 mode 选择列表引擎
			if h.mode == mode_ripgrep {
				h.list_files(w, r, rel)    // 进程调用 rg 递归列出目标路径下的全部文件
			} else {
				h.list_dir_json(w, r, full) // fs 引擎：单层目录列表
			}
			return
		}
		h.list_dir(w, full, name)
		return
	}

	// api 模式 POST 仅用于目录列表（提供 -g 通配），落在文件上无意义
	if h.api && r.Method != http.MethodGet {
		http.Error(w, "405 method not allowed", http.StatusMethodNotAllowed)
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

// 渲染目录列表：目录在前、文件在后，各自按文件名排序（仅 fs HTML 模式；fs-api 走 list_files）
func (h *fs_handler) list_dir(w http.ResponseWriter, dir, name string) {
	entries, err := h.collect_entries(dir)
	if err != nil {
		http.Error(w, "404 page not found", http.StatusNotFound)
		return
	}

	display := strings.TrimSuffix(name, "/")
	if display == "" {
		display = "/"
	}
	h.write_html_list(w, display, entries)
}

// 读目录并整理成有序条目：show_hidden 关闭时过滤 "." 开头的条目；目录在前、文件在后，各自按文件名排序
func (h *fs_handler) collect_entries(dir string) ([]os.DirEntry, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var dirs, files []os.DirEntry
	for _, e := range entries {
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
	return all, nil
}

// fs-api 的 fs 引擎：os.ReadDir 单层目录列表，目录在前（带 "/"）、文件在后，各按名排序
func (h *fs_handler) list_dir_json(w http.ResponseWriter, r *http.Request, dir string) {
	entries, err := h.collect_entries(dir)
	if err != nil {
		http.Error(w, "404 page not found", http.StatusNotFound)
		return
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() {
			name += "/"
		}
		names = append(names, name)
	}
	h.write_json_names(w, truncate(names, h.limit_of(r)))
}

// URL 参数 max：限制列表输出条数；显式 0 不限制；缺省或非法值（负数/非数字）回落 default_max
func (h *fs_handler) limit_of(r *http.Request) int {
	n, err := strconv.Atoi(r.URL.Query().Get("max"))
	if err != nil || n < 0 {
		return default_max
	}
	return n
}

// 超出 limit 时截断（limit<=0 不限制）
func truncate(list []string, limit int) []string {
	if limit > 0 && len(list) > limit {
		return list[:limit]
	}
	return list
}

// 输出 JSON 字符串数组
func (h *fs_handler) write_json_names(w http.ResponseWriter, names []string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if err := json.NewEncoder(w).Encode(names); err != nil {
		log.Printf("fs-api 编码列表失败: %v", err)
	}
}

// fs-api 目录列表：进程调用 rg --files 递归列出目标路径下的全部文件，返回 JSON 路径数组
// 等价命令：rg [--hidden] --no-ignore --files [--glob=通配...] [路径]；路径与输出均相对 root
func (h *fs_handler) list_files(w http.ResponseWriter, r *http.Request, rel string) {
	args := make([]string, 0, 8)
	if h.show_hidden {
		args = append(args, "--hidden") // show_hidden 决定是否列出 "." 开头的隐藏文件
	}
	args = append(args, "--no-ignore", "--files")

	// POST body 每行一个通配模式，逐行转成 --glob=...（等价 -g）；GET 无模式，默认全部显示
	if r.Method == http.MethodPost {
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 64<<10))
		if err != nil {
			http.Error(w, "400 bad request", http.StatusBadRequest)
			return
		}
		for _, line := range strings.Split(string(body), "\n") {
			if p := strings.TrimSpace(line); p != "" {
				args = append(args, "--glob="+p)
			}
		}
	}

	// 目标路径作为 rg 的位置参数（参考指令中的 [path]）；加 "./" 前缀避免 "-" 开头的名字被当成选项
	if rel != "" {
		if strings.HasPrefix(rel, "-") {
			rel = "./" + rel
		}
		args = append(args, rel)
	}

	cmd := exec.Command("rg", args...)
	cmd.Dir = h.root
	out, err := cmd.Output()
	if err != nil {
		// rg 约定退出码 1 = 无匹配，按空列表处理；其余（含 rg 不可用）按服务端错误处理
		var ee *exec.ExitError
		if !errors.As(err, &ee) || ee.ExitCode() != 1 {
			log.Printf("fs-api 调用 rg 失败: %v", err)
			http.Error(w, "500 internal error", http.StatusInternalServerError)
			return
		}
	}

	files := strings.Split(strings.TrimRight(string(out), "\n"), "\n")
	if len(files) == 1 && files[0] == "" {
		files = []string{} // 空目录输出 [] 而非 [""]
	}

	// rg 的 --glob 匹配优先于隐藏过滤：无 --hidden 时，通配命中的隐藏文件仍会出现在输出里；
	// 这里按 show_hidden 兜底剔除，保证隐藏文件无任何运行时旁路
	if !h.show_hidden {
		visible := make([]string, 0, len(files))
		for _, p := range files {
			if !has_hidden_component(p) {
				visible = append(visible, p)
			}
		}
		files = visible
	}
	sort.Strings(files) // rg 并行遍历输出顺序不定，排序保证结果稳定

	h.write_json_names(w, truncate(files, h.limit_of(r)))
}

func (h *fs_handler) write_html_list(w http.ResponseWriter, display string, all []os.DirEntry) {
	var b strings.Builder
	b.WriteString("<!DOCTYPE html>\n<html>\n<head>\n<meta charset=\"utf-8\">\n")
	b.WriteString("<title>fs " + html.EscapeString(display) + "</title>\n</head>\n<body>\n")
	b.WriteString("<h2>fs " + html.EscapeString(display) + "</h2>\n")
	b.WriteString("<hr>\n<ul>\n")

	// 父目录链接（根目录除外）
	if display != "/" {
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
