# fs_server（service 分支）

基于 Go 的轻量文件服务。单进程提供 HTTP(S) Web 服务，通过 yaml 配置文件把一个或多个本地文件夹以只读形式（fs 目录浏览 / web 静态文件）通过 `GET` 暴露出去，面向 Linux 终端部署。

> 本分支是 `main` 分支的分岔：在 main 全部基础功能之上，增加了 web 静态文件服务。只要 fs 目录浏览时请使用 `main` 分支。

## 功能

- **HTTP 服务（:3000）**：默认监听 `:3000`，端口可在配置文件中修改
- **HTTPS 服务**：配置 `tls.enable: true` 后同一端口切换为 TLS 端点（证书/私钥路径可配，`public/` 内置自签证书随构建拷贝到 `dist/`）
- **fs 文件服务**：prefix 映射到 root，通过 `GET <prefix>/...` 浏览目录与下载文件，仅允许 GET；支持数组配置多个映射
- **web 静态文件服务**：prefix 映射到另一 root；文件存在则返回，不存在一律 404（无目录列表，缺失交给页面 JS 处理）；prefix 设为 `/` 时接管全站根路径（fs 前缀不受影响）；支持数组配置多个映射
- **隐藏文件控制**：`fs.show_hidden: false`（缺省）时隐藏文件（"." 开头）完全不可访问——目录列表过滤点条目、直接访问路径含点段一律返回 404（无任何运行时旁路）；置为 `true` 后全部正常可见；手动调整即修改配置文件后重启（systemd 自动拉起），每条 fs 映射独立设置
- **yaml 配置**：`-config` 传入配置文件路径，端口、TLS、fs/web 映射集中管理，全部有缺省值

## 目录结构

```
.
├── script/
│   └── build.sh        # 一键构建脚本
├── src/                # Go 源码（module: fs_server）
├── public/             # 随二进制分发的资源（TLS 证书等）
│   ├── server.crt
│   └── server.key
├── config/
│   ├── config.yaml     # 配置文件
│   └── example.service # systemd 用户服务示例
└── .vscode/
    └── tasks.json      # VS Code 一键构建任务
```

## 配置文件

`config/config.yaml`（单对象写法，与列表写法等价）：

```yaml
port: 3000          # 监听端口，缺省 3000

tls:
  enable: false     # true 时以 HTTPS 监听
  cert: server.crt  # 证书路径（相对运行目录）
  key: server.key   # 私钥路径（相对运行目录）

fs:
  root: ./files     # 对外暴露的文件夹（相对运行目录）
  prefix: /fs       # GET 访问前缀
  show_hidden: false # 隐藏文件（"." 开头）是否可见；false 时完全不可访问，改配置后重启生效

web:
  root: ./www       # 静态文件根目录（相对运行目录）
  prefix: /web      # GET 访问前缀；设为 "/" 时接管全站根路径
```

数组写法（多组映射；各组独立 root/prefix/show_hidden）：

```yaml
fs:
  - root: /data/movies
    prefix: /movies
  - root: /data/docs
    prefix: /docs
    show_hidden: true

web:
  - root: ./dist            # 前端静态资源
    prefix: /app
  - root: ./www             # 接管根路径
    prefix: /
```

说明：

- 相对路径均相对于程序运行目录（`dist/`）
- `port`、`tls` 与 fs/web 各字段省略时使用缺省值：端口 `3000`、HTTP 明文、fs 根 `./files` + `/fs` 前缀 + 隐藏文件不可访问、web 根 `./www` + `/web` 前缀
- fs/web 段可写单个对象或对象列表，两种写法可混用；所有前缀（fs+web 合并）必须全局唯一，重复在启动时报错退出；嵌套前缀允许（如 fs `/docs` 与 fs `/docs/private`），注册时按 prefix 降序排列，长前缀（更具体）优先匹配，不会被短前缀覆盖
- `fs.prefix` 不允许为 `/`（fs 依赖目录列表语义）；web 前缀 `/` 至多一条，作为 catch-all 最后注册
- 启用 TLS 后同一端口只提供 HTTPS；自签证书已在 `subjectAltName` 中包含 `localhost` / `127.0.0.1`，浏览器访问不会遇到告警页

## 一键构建

脚本会新建 `dist/` 文件夹，把编译出的二进制和 `public/` 下的内容一并拷贝进去。第一个参数为二进制名（缺省 `go_bin`）：

```sh
./script/build.sh            # 产出 dist/go_bin
./script/build.sh fs         # 产出 dist/fs
```

构建产物布局（程序按相对路径读取资源，请在 `dist/` 目录内运行）：

```
dist/
├── go_bin          # 可执行文件（名字由第一个参数指定）
├── server.crt      # 来自 public/
└── server.key      # 来自 public/
```

**VS Code 一键构建**：按 `Ctrl+Shift+B`（或 Terminal → Run Task）执行默认任务 `build: 一键构建`，即调用 `script/build.sh`。

**进阶用法**：

```sh
DIST_DIR=/tmp/out ./script/build.sh            # 自定义输出目录
GOOS=arm64 GOARCH=arm64 ./script/build.sh      # 交叉编译（环境变量透传给 go build）
```

## 运行

```sh
cd dist
mkdir -p files            # fs 根目录（按配置）
echo hello > files/hello.txt
mkdir -p www              # web 根目录（按配置）
echo '<h1>hi</h1>' > www/index.html
./go_bin -config ../config/config.yaml
```

访问：

```sh
curl http://localhost:3000/fs/       # 列出 fs 根目录
curl http://localhost:3000/fs/hello.txt
curl http://localhost:3000/web/          # web 模式：返回 www/index.html
curl http://localhost:3000/web/app.js    # 存在则返回；不存在返回 404，由页面 JS 处理
```

启用 HTTPS（配置 `tls.enable: true` 后重新构建运行）：

```sh
curl -k https://localhost:3000/fs/
```

运行后流程：http(s) 服务前台监听，启动日志逐行打印全部 fs/web 映射；服务随进程存活，由 systemd 守护。

注意：

- fs 服务是只读的，仅允许 `GET`（其他方法返回 405）；不会改动所暴露的文件夹
- `fs.root` 指向的文件夹不存在时服务仍会启动，只是访问时 404，并在日志中告警
- 隐藏文件指 `.` 开头的条目；`fs.show_hidden: false` 时列表过滤点条目、且路径任一段以 `.` 开头的访问（含文件、目录、目录列表）一律 404，请求参数/Cookie 均无效；需要查看时改配置重启
- web 模式无目录列表：目录请求回退到目录内 `index.html`（无则 404）；其余路径文件存在则返回、不存在一律 404，不做任何兜底，缺失资源由页面 JS 自行处理

## systemd 部署

参考 `config/example.service`，把 `[dir_path]` 替换为 `dist/` 绝对路径、`[exec_path]` 替换为二进制绝对路径（如需指定配置文件可追加 `-config /path/config.yaml`）后，放置到 `~/.config/systemd/user/` 并 `systemctl --user enable --now fs_server`。
