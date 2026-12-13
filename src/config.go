/** 配置文件加载，yaml 格式；端口/TLS 走缺省值，fs/fs-api/web 均无缺省值，配置了才启动；支持单对象或对象列表两种写法 */
package main

import (
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

const (
	default_port   = 3000
	default_cert   = "server.crt"
	default_key    = "server.key"
	default_chrome = "/usr/bin/chromium-browser"
)

type config struct {
	Port    int                `yaml:"port"`
	TLS     tls_config         `yaml:"tls"`
	FS      fs_config_list     `yaml:"fs"`
	FSAPI   fs_api_config_list `yaml:"fs_api"`
	Web     web_config_list    `yaml:"web"`
	Service service_option     `yaml:"service"`
}

type tls_config struct {
	Enable bool   `yaml:"enable"`
	Cert   string `yaml:"cert"`
	Key    string `yaml:"key"`
}

type fs_config struct {
	Root       string `yaml:"root"`
	Prefix     string `yaml:"prefix"`
	ShowHidden bool   `yaml:"show_hidden"`
}

// fs-api 在 fs 字段基础上增加 mode：目录列表引擎，ripgrep（缺省，进程调用递归列出全部文件）
// 或 fs（os.ReadDir 单层目录列表，目录名带 "/"）
type fs_api_config struct {
	Root       string `yaml:"root"`
	Prefix     string `yaml:"prefix"`
	ShowHidden bool   `yaml:"show_hidden"`
	Mode       string `yaml:"mode"`
}

type service_option struct {
	Chrome string `yaml:"chrome"`
}

type web_config struct {
	Root   string `yaml:"root"`
	Prefix string `yaml:"prefix"`
}

// fs 配置允许 yaml 写单个对象或对象列表，统一解成列表
type fs_config_list []fs_config

func (l *fs_config_list) UnmarshalYAML(value *yaml.Node) error {
	return decode_target_list(value, (*[]fs_config)(l))
}

// fs-api 配置允许 yaml 写单个对象或对象列表，统一解成列表
type fs_api_config_list []fs_api_config

func (l *fs_api_config_list) UnmarshalYAML(value *yaml.Node) error {
	return decode_target_list(value, (*[]fs_api_config)(l))
}

// web 配置允许 yaml 写单个对象或对象列表，统一解成列表
type web_config_list []web_config

func (l *web_config_list) UnmarshalYAML(value *yaml.Node) error {
	return decode_target_list(value, (*[]web_config)(l))
}

// 单对象写法等价于单元素列表；空值（"fs:" 后无内容）解出一个零值对象，
// fs/fs-api/web 的零值条目都会被剔除（未配置不启动）
func decode_target_list[T any](value *yaml.Node, out *[]T) error {
	if value.Kind == yaml.SequenceNode {
		return value.Decode(out)
	}
	var one T
	if err := value.Decode(&one); err != nil {
		return err
	}
	*out = append(*out, one)
	return nil
}

func load_config(path string) (*config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取配置文件失败: %w", err)
	}

	cfg := &config{}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %w", err)
	}
	cfg.fill_default()
	if err := cfg.normalize_targets(); err != nil {
		return nil, err
	}

	return cfg, nil
}

func (c *config) fill_default() {
	if c.Port <= 0 {
		c.Port = default_port
	}
	if c.TLS.Cert == "" {
		c.TLS.Cert = default_cert
	}
	if c.TLS.Key == "" {
		c.TLS.Key = default_key
	}
}

// 归一化 fs/fs-api/web 列表：三者均无缺省值（未配置不启动）；统一前缀形式、校验前缀冲突
func (c *config) normalize_targets() error {
	// 无参数的零值条目（如 "fs:" 后无内容、数组里的 {}）直接剔除，不启动服务
	c.FS = prune_unmounted(c.FS)
	c.FSAPI = prune_unmounted(c.FSAPI)
	c.Web = prune_unmounted(c.Web)

	for i := range c.FS {
		t := &c.FS[i]
		if t.Root == "" || t.Prefix == "" {
			return fmt.Errorf("fs.root 与 fs.prefix 必须同时配置")
		}
		t.Prefix = normalize_prefix(t.Prefix, "")
		if t.Prefix == "/" {
			return fmt.Errorf("fs.prefix 不能为 \"/\"（根路径请交给 web 模式接管）")
		}
	}
	for i := range c.FSAPI {
		t := &c.FSAPI[i]
		if t.Root == "" || t.Prefix == "" {
			return fmt.Errorf("fs_api.root 与 fs_api.prefix 必须同时配置")
		}
		if t.Mode == "" {
			t.Mode = mode_ripgrep // mode 缺省 ripgrep
		} else if t.Mode != mode_fs && t.Mode != mode_ripgrep {
			return fmt.Errorf("fs_api.mode 仅支持 \"fs\" 或 \"ripgrep\"，当前为 %q", t.Mode)
		}
		t.Prefix = normalize_prefix(t.Prefix, "")
		if t.Prefix == "/" {
			return fmt.Errorf("fs_api.prefix 不能为 \"/\"（根路径请交给 web 模式接管）")
		}
	}
	for i := range c.Web {
		t := &c.Web[i]
		if t.Root == "" || t.Prefix == "" {
			return fmt.Errorf("web.root 与 web.prefix 必须同时配置")
		}
		t.Prefix = normalize_prefix(t.Prefix, "")
	}

	// 所有前缀（fs+fs-api+web 合并）必须全局唯一；嵌套允许，注册时按 prefix 降序（长前缀优先）防路径覆盖
	seen := make([]string, 0, len(c.FS)+len(c.FSAPI)+len(c.Web))
	for i := range c.FS {
		seen = append(seen, c.FS[i].Prefix)
	}
	for i := range c.FSAPI {
		seen = append(seen, c.FSAPI[i].Prefix)
	}
	for i := range c.Web {
		seen = append(seen, c.Web[i].Prefix)
	}
	for a := range seen {
		for b := a + 1; b < len(seen); b++ {
			if seen[a] == seen[b] {
				return fmt.Errorf("prefix 重复: %q", seen[a])
			}
		}
	}
	return nil
}

// 前缀统一成 "/xxx" 形式，去掉首尾多余的斜杠；空值用缺省
func normalize_prefix(prefix, def string) string {
	if prefix == "" {
		return def
	}
	return "/" + strings.Trim(prefix, "/")
}

// 无参数（零值）的挂载条目视为未配置，从列表中剔除，不启动对应服务
func prune_unmounted[T interface{ zero_mount() bool }](list []T) []T {
	out := make([]T, 0, len(list))
	for _, t := range list {
		if !t.zero_mount() {
			out = append(out, t)
		}
	}
	return out
}

// 零值条目（root 与 prefix 均空）视为未配置
func (t fs_config) zero_mount() bool     { return t.Root == "" && t.Prefix == "" }
func (t fs_api_config) zero_mount() bool { return t.Root == "" && t.Prefix == "" }
func (t web_config) zero_mount() bool    { return t.Root == "" && t.Prefix == "" }
