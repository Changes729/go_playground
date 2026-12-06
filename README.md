# fs_server（service 分支）

基于 Go 的轻量文件服务。单进程提供 HTTP(S) Web 服务，通过 yaml 配置文件指定一个本地文件夹，以只读文件系统（fs）的形式通过 `GET` 暴露出去；启动后自动以 Kiosk 模式拉起 chromium-browser 全屏展示 fs 页面，面向 Linux 一体机终端部署。

> 本分支是 `main` 分支的分岔：在 main 全部基础功能之上，增加了 chrome 前端窗口。不需要浏览器前端时请使用 `main` 分支。

## 功能

- **HTTP 服务（:3000）**：默认监听 `:3000`，端口可在配置文件中修改
- **HTTPS 服务**：配置 `tls.enable: true` 后同一端口切换为 TLS 端点（证书/私钥路径可配，`public/` 内置自签证书随构建拷贝到 `dist/`）
- **fs 文件服务**：配置文件指定一个文件夹，通过 `GET <prefix>/...` 浏览目录与下载文件，仅允许 GET
- **Chrome 前端**：启动后等待服务端口就绪，自动以 Kiosk 模式拉起 chromium-browser 全屏打开本机 fs 页面；chrome 退出后进程随之退出
- **隐藏文件控制**：`fs.show_hidden: false`（缺省）时隐藏文件（"." 开头）完全不可访问——目录列表过滤点条目、直接访问路径含点段一律返回 404（无任何运行时旁路）；置为 `true` 后全部正常可见；手动调整即修改配置文件后重启（systemd 自动拉起）
- **yaml 配置**：`-config` 传入配置文件路径，端口、TLS、fs、chrome 选项集中管理，全部有缺省值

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
│   └── config.yaml     # 示例配置文件
└── .vscode/
    └── tasks.json      # VS Code 一键构建任务
```

## 配置文件

`config/config.yaml`：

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

service:
  chrome: /usr/bin/chromium-browser  # 前端浏览器可执行文件
```

说明：

- 相对路径均相对于程序运行目录（`dist/`）
- `port`、`tls`、`fs`、`service` 任意字段省略时使用缺省值：端口 `3000`、HTTP 明文、`/fs` 前缀、隐藏文件不可见、`/usr/bin/chromium-browser`
- 启用 TLS 后同一端口只提供 HTTPS；自签证书已在 `subjectAltName` 中包含 `localhost` / `127.0.0.1`，chrome 启动时会自动附加 `--ignore-certificate-errors` 跳过告警页
- 换用其他 Chromium 内核浏览器（如 `google-chrome-stable`）只需修改 `service.chrome`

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
./go_bin -config ../config/config.yaml
```

访问：

```sh
curl http://localhost:3000/          # 服务信息
curl http://localhost:3000/fs/       # 列出 fs 根目录
curl http://localhost:3000/fs/hello.txt
```

启用 HTTPS（配置 `tls.enable: true` 后重新构建运行）：

```sh
curl -k https://localhost:3000/fs/
```

运行后流程：http(s) 服务先在后台监听，主流程等待 `127.0.0.1:<port>` 就绪后拉起 chrome kiosk 全屏打开 `http://localhost:<port><prefix>/`；chrome 被关闭时进程以 0 退出，chrome 启动失败（如未安装浏览器）或崩溃时以非 0 码退出。

注意：

- fs 服务是只读的，仅允许 `GET`（其他方法返回 405）；不会改动所暴露的文件夹
- `fs.root` 指向的文件夹不存在时服务仍会启动，只是访问时 404，并在日志中告警
- 隐藏文件指 `.` 开头的条目；隐藏模式下点文件从列表过滤、直接访问路径含点段也返回 404，点页面开关即可临时查看（服务端全局状态，对所有客户端一致）
- 无桌面环境的部署机无法显示 chrome 窗口，chrome 启动失败会导致进程退出

## systemd 部署

参考 `config/example.service`，把 `[dir_path]` 替换为 `dist/` 绝对路径、`[exec_path]` 替换为二进制绝对路径（如需指定配置文件可追加 `-config /path/config.yaml`）后，放置到 `~/.config/systemd/user/` 并 `systemctl --user enable --now fs_server`。
