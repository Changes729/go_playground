/** 配置文件加载，yaml 格式，缺省值兜底；fs/web 支持单对象或对象列表两种写法 */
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
	default_root   = "./files"
	default_prefix = "/fs"
	default_chrome = "/usr/bin/chromium-browser"

	default_web_root   = "./www"
	default_web_prefix = "/web"
)

type config struct {
	Port    int             `yaml:"port"`
	TLS     tls_config      `yaml:"tls"`
	FS      fs_config_list  `yaml:"fs"`
	Web     web_config_list `yaml:"web"`
	Service service_option  `yaml:"service"`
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

// web 配置允许 yaml 写单个对象或对象列表，统一解成列表
type web_config_list []web_config

func (l *web_config_list) UnmarshalYAML(value *yaml.Node) error {
	return decode_target_list(value, (*[]web_config)(l))
}

// 单对象写法等价于单元素列表；空值（"fs:" 后无内容）解出一个零值对象，由缺省值兜底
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

// 归一化 fs/web 列表：补缺省值、统一前缀形式、校验前缀冲突
func (c *config) normalize_targets() error {
	// 段缺失或为空时补一个零值条目，走缺省值，保持旧行为
	if len(c.FS) == 0 {
		c.FS = append(c.FS, fs_config{})
	}
	if len(c.Web) == 0 {
		c.Web = append(c.Web, web_config{})
	}

	for i := range c.FS {
		t := &c.FS[i]
		if t.Root == "" {
			t.Root = default_root
		}
		t.Prefix = normalize_prefix(t.Prefix, default_prefix)
		if t.Prefix == "/" {
			return fmt.Errorf("fs.prefix 不能为 \"/\"（根路径请交给 web 模式接管）")
		}
	}
	for i := range c.Web {
		t := &c.Web[i]
		if t.Root == "" {
			t.Root = default_web_root
		}
		t.Prefix = normalize_prefix(t.Prefix, default_web_prefix)
	}

	// 所有前缀（fs+web 合并）必须全局唯一；嵌套允许，注册时按 prefix 降序（长前缀优先）防路径覆盖
	seen := make([]string, 0, len(c.FS)+len(c.Web))
	for i := range c.FS {
		seen = append(seen, c.FS[i].Prefix)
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
