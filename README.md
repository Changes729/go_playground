# Go-Flat

[中文](#中文) | [English](#english)

---

## 中文

一个对 Flat-file CMS 友好的轻量文件服务。单进程提供 HTTP(S) 服务，通过 yaml 配置文件把本地资源挂载到网页上：

- **fs** —— 把本地文件夹以只读方式暴露在网页上（目录列表 + `GET` 下载）；
- **fs-api** —— 配置与 fs 完全一致，但目录列表返回纯 JSON 文件名数组而非 HTML，目录名以 `/` 结尾，适合给前端/脚本程序消费；
- **web** —— 挂载本地静态网页，未命中的路径一律兜底到站点入口 `index.html`，由前端接管路由（天然的 Flat-file CMS / SPA 前端页面）。

### 为什么做这个

从相关性来说，Go-Flat 和 [dufs](https://github.com/sigoden/dufs) 很像：希望用非常简单的技术栈（Go + gorilla/mux + yaml.v3），满足清晰精简的需求。

初步调研的结论是 [caddy](https://github.com/caddyserver/caddy) 可以完全覆盖本工程的全部功能，但是 `less is more`——本工程仅在限定设计考量下，提供尽可能精简的设计与解决方案。

### 功能

- **HTTP(S) 服务**：默认监听 `:3000`；配置 `tls.enable: true` 后同一端口切换为 HTTPS（证书/私钥路径可配，`public/` 内置自签证书随构建拷贝到 `dist/`）
- **fs 文件服务**：prefix 映射 root，`GET <prefix>/...` 浏览目录与下载文件，仅允许 GET（只读）；`show_hidden: false` 时隐藏文件（`.` 开头）完全不可访问；无缺省值，未配置不启动；支持数组配置多个映射
- **fs-api 文件服务**：配置与 fs 完全一致（root/prefix/show_hidden），目录列表返回纯 JSON 文件名数组（目录在前、文件在后，目录名以 `/` 结尾）；文件下载行为与 fs 相同；无缺省值，未配置不启动；支持数组配置多个映射
- **web 静态文件服务**：prefix 映射 root，文件存在则返回；未命中路径一律通配符兜底到站点入口 `index.html`（`/` 挂载点），默认由前端接管处理；无缺省值，未配置不启动；支持数组配置多个映射
- **yaml 配置**：仅端口/TLS 有缺省值；fs/fs-api/web 均无缺省值，配置了才启动，`-config` 一参接管全部映射

### 快速开始

```sh
./script/build.sh          # 编译并产出 dist/（二进制 + public/ 资源）
cd dist
./go_bin -config ../config/config.yaml
```

默认配置下访问：

```sh
curl http://localhost:3000/fs/       # fs：HTML 目录列表 + 只读下载
curl http://localhost:3000/fs-api/   # fs-api：JSON 文件名数组 + 只读下载
curl http://localhost:3000/          # web：静态页面，未命中路径兜底到 index.html
```

### 配置

`config/config.yaml.example`（fs/fs-api/web 均支持单对象或对象列表两种写法）：

```yaml
port: 3000          # 监听端口，缺省 3000

tls:
  enable: false     # true 时同一端口以 HTTPS 监听
  cert: server.crt  # 证书路径（相对运行目录）
  key: server.key   # 私钥路径（相对运行目录）

fs:
  root: test/www    # 对外暴露的文件夹（相对运行目录）
  prefix: /fs       # GET 访问前缀
  show_hidden: false  # 隐藏文件是否可见；false 时完全不可访问，改配置后重启生效

fs_api:
  root: test/www    # 与 fs 配置字段完全一致
  prefix: /fs-api   # 目录列表返回 JSON 文件列表而非 HTML
  show_hidden: false

web:
  root: test/www    # 静态文件根目录（相对运行目录）
  prefix: /         # 设为 "/" 时接管全站根路径，未命中路径兜底到 index.html
```

说明：

- 相对路径均相对于程序运行目录；缺省值仅端口 `3000` 与 HTTP 明文；fs/fs-api/web 均**无缺省值**，未配置（或写成空值）就不启动，`root` 与 `prefix` 必须同时配置，只写其一会启动报错
- 所有前缀（fs + fs-api + web 合并）必须全局唯一；注册时按前缀降序排列，长前缀（更具体）优先匹配，`/` catch-all 天然落在最后
- `fs.prefix` 与 `fs_api.prefix` 均不允许为 `/`（两者依赖目录列表语义）；web 前缀 `/` 至多一条

运行示例：`go run ./src -config config/config.yaml`，`test/` 下的测试页演示了 fs 目录列表与前端 JS 路由两种模式。

### systemd 部署

参考 `config/example.service`，把 `[dir_path]`、`[exec_path]`、`[config_path]` 替换为实际绝对路径后，放置到 `~/.config/systemd/user/` 并 `systemctl --user enable --now fs_server`。

---

## English

A lightweight file service that is friendly to Flat-file CMS. A single process serves HTTP(S), mounting local resources onto the web via a yaml config file:

- **fs** — exposes a local folder as read-only content on the web (directory listing + `GET` downloads);
- **fs-api** — identical configuration to fs, but directory listings return a plain JSON array of file names instead of HTML, with `/` appended to directory names, meant for front ends/scripts;
- **web** — mounts a local static site; any unmatched path falls back to the site entry `index.html`, letting the front end take over routing (a natural fit for Flat-file CMS / SPA pages).

### Why this exists

In terms of relevance, Go-Flat is similar to [dufs](https://github.com/sigoden/dufs): the goal is a very simple tech stack (Go + gorilla/mux + yaml.v3) that satisfies clear, minimal requirements.

Initial research suggests [caddy](https://github.com/caddyserver/caddy) can already cover every feature of this project, but `less is more` — this project deliberately offers the leanest possible design and solution under a limited set of design considerations.

### Features

- **HTTP(S) service**: listens on `:3000` by default; with `tls.enable: true` the same port switches to HTTPS (cert/key paths configurable; the self-signed certs bundled in `public/` are copied into `dist/` at build time)
- **fs file service**: prefix maps to root; browse directories and download files via `GET <prefix>/...`, GET-only (read-only); with `show_hidden: false`, hidden files (starting with `.`) are completely inaccessible; no default — not started unless configured; supports multiple mappings as a list
- **fs-api file service**: configuration identical to fs (root/prefix/show_hidden); directory listings return a plain JSON array of file names (dirs first, files after, `/` appended to directory names); file downloads behave the same as fs; no default — not started unless configured; supports multiple mappings as a list
- **web static file service**: prefix maps to root; existing files are served as-is; any unmatched path falls back to the site entry `index.html` (the `/` mount point), where the front end takes over by default; no default — not started unless configured; supports multiple mappings as a list
- **yaml config**: only port/TLS have defaults; fs/fs-api/web have none and only start when configured; a single `-config` flag manages all mappings

### Quick start

```sh
./script/build.sh          # builds and produces dist/ (binary + public/ assets)
cd dist
./go_bin -config ../config/config.yaml
```

With the default config:

```sh
curl http://localhost:3000/fs/       # fs: HTML directory listing + read-only downloads
curl http://localhost:3000/fs-api/   # fs-api: JSON name array + read-only downloads
curl http://localhost:3000/          # web: static pages, unmatched paths fall back to index.html
```

### Configuration

`config/config.yaml.example` (fs, fs-api, and web all accept either a single object or a list):

```yaml
port: 3000          # listen port, default 3000

tls:
  enable: false     # true serves HTTPS on the same port
  cert: server.crt  # certificate path (relative to the working directory)
  key: server.key   # private key path (relative to the working directory)

fs:
  root: test/www    # folder to expose (relative to the working directory)
  prefix: /fs       # GET access prefix
  show_hidden: false  # whether hidden files are visible; false = fully inaccessible, restart after changes

fs_api:
  root: test/www    # same fields as fs
  prefix: /fs-api   # directory listings return a JSON file list instead of HTML
  show_hidden: false

web:
  root: test/www    # static file root (relative to the working directory)
  prefix: /         # "/" takes over the whole site root, unmatched paths fall back to index.html
```

Notes:

- Relative paths resolve against the working directory; only port `3000` and plain HTTP have defaults; fs/fs-api/web have **no defaults** — they only start when configured (both `root` and `prefix` required; providing only one is a startup error)
- All prefixes (fs + fs-api + web combined) must be globally unique; routes register in descending prefix order, so longer (more specific) prefixes match first, and the `/` catch-all naturally comes last
- Neither `fs.prefix` nor `fs_api.prefix` may be `/` (both rely on directory-listing semantics); at most one web prefix may be `/`

Try it with: `go run ./src -config config/config.yaml` — the test pages under `test/` demonstrate both the fs directory listing and front-end JS routing.

### systemd deployment

See `config/example.service`; replace `[dir_path]`, `[exec_path]`, and `[config_path]` with real absolute paths, drop the unit into `~/.config/systemd/user/`, then `systemctl --user enable --now fs_server`.
