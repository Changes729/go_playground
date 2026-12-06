/** 配置文件加载，yaml 格式，缺省值兜底 */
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
)

type config struct {
	Port    int            `yaml:"port"`
	TLS     tls_config     `yaml:"tls"`
	FS      fs_config      `yaml:"fs"`
	Service service_option `yaml:"service"`
}

type tls_config struct {
	Enable bool   `yaml:"enable"`
	Cert   string `yaml:"cert"`
	Key    string `yaml:"key"`
}

type fs_config struct {
	Root       string `yaml:"root"`
	Prefix     string `yaml:"prefix"`
	ShowHidden bool   `yaml:"show_hidden"` // 隐藏文件初始是否可见，运行时可被页面开关覆盖
}

type service_option struct {
	Chrome string `yaml:"chrome"`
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
	if c.FS.Root == "" {
		c.FS.Root = default_root
	}
	if c.FS.Prefix == "" {
		c.FS.Prefix = default_prefix
	} else {
		// 统一成 "/xxx" 形式，去掉首尾多余的斜杠
		c.FS.Prefix = "/" + strings.Trim(c.FS.Prefix, "/")
	}
	if c.Service.Chrome == "" {
		c.Service.Chrome = default_chrome
	}
}

// 对外访问地址，形如 http://localhost:3000/fs/
func (c *config) base_url() string {
	scheme := "http"
	if c.TLS.Enable {
		scheme = "https"
	}
	return fmt.Sprintf("%s://localhost:%d%s/", scheme, c.Port, c.FS.Prefix)
}
