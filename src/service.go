/** service 前端：等待服务端口就绪后，以 kiosk 模式拉起 chrome 全屏展示页面 */
package main

import (
	"fmt"
	"log"
	"net"
	"os/exec"
	"time"
)

// 轮询本机端口，等待 http(s) 服务就绪
func wait_port(addr string, timeout time.Duration) bool {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		conn, err := net.DialTimeout("tcp", addr, time.Second)
		if err == nil {
			conn.Close()
			return true
		}
		time.Sleep(100 * time.Millisecond)
	}
	return false
}

// 启动 chrome 打开本机 fs 页面，阻塞到 chrome 退出；chrome 退出后进程随之结束，由 systemd 重启
func launch_chrome(cfg *config) {
	url := cfg.base_url()

	if !wait_port(fmt.Sprintf("127.0.0.1:%d", cfg.Port), 10*time.Second) {
		log.Printf("端口 %d 未就绪，仍尝试启动 chrome", cfg.Port)
	}

	// 与参考实现一致的 kiosk 参数；自签证书时跳过告警页
	args := []string{
		"--disable-popup-blocking",
		"--no-first-run",
		"--disable-desktop-notifications",
		"--incognito",
	}
	if cfg.TLS.Enable {
		args = append(args, "--ignore-certificate-errors")
	}
	args = append(args, "--kiosk", url)

	log.Printf("launching chrome: %s %v", cfg.Service.Chrome, args)
	chrome := exec.Command(cfg.Service.Chrome, args...)
	if err := chrome.Run(); err != nil {
		// chrome 异常退出（如二进制不存在、崩溃）按失败码退出，便于 systemd Restart=on-failure 识别
		log.Fatalf("chrome 异常退出: %v", err)
	}

	log.Println("chrome 已退出，进程结束")
}
