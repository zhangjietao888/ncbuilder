// restart 命令与常驻 OP 监控
package main

import (
	"fmt"
	"time"
)

// cmdRestart 用上次的服务器和账号重新进服。
//
// 用法：在 REPL 里输入 restart 一个词就够了。
//
// 它做的事：
//  1. 断掉当前连接
//  2. 用缓存的 serverCode + cred 重新走一遍「换链 → 拿地址 → 连接」
//  3. 进服后等命令通道就绪、检查 OP
//
// 不改账号、不改服务器 —— 这两样都是启动时定下来的，存在 a.cred 和 a.serverCode 里。
func (a *App) cmdRestart() error {
	if a.serverCode == "" {
		return fmt.Errorf("还不知道要进哪个服：先正常进一次服，restart 才能记住它")
	}
	if a.cred == nil {
		return fmt.Errorf("没有可用的登录凭据：先用账号登录一次")
	}
	if a.busy.Load() {
		return fmt.Errorf("正在导入，先输入 stop 再 restart")
	}

	fmt.Printf("  重新进服：租赁服 %s，账号 %s\n", a.serverCode, a.credAccount())
	start := time.Now()

	a.close()
	time.Sleep(time.Second)

	conn, err := a.connect()
	if err != nil {
		return fmt.Errorf("连接失败: %w", err)
	}
	a.conn = conn

	fmt.Printf("  已重新进服（用时 %v）\n", time.Since(start).Round(time.Millisecond))
	a.afterReconnect()
	return nil
}

// credAccount 返回给人看的账号（手机号脱敏只留后 4 位）
func (a *App) credAccount() string {
	if a.cred == nil {
		return "(未知)"
	}
	if a.cred.Account == "" {
		return "(一键登录)"
	}
	s := a.cred.Account
	if len(s) > 8 && s[0] >= '0' && s[0] <= '9' {
		// 手机号
		return "****" + s[len(s)-4:]
	}
	// 邮箱：只留 @ 前第一位和后两位
	if i := indexByte(s, '@'); i > 2 {
		return string(s[0]) + "***" + s[i-1:i] + s[i:]
	}
	return s
}

func indexByte(s string, b byte) int {
	for i := 0; i < len(s); i++ {
		if s[i] == b {
			return i
		}
	}
	return -1
}

// opWatchInterval 常驻 OP 监控的间隔
const opWatchInterval = 30 * time.Second

// opRetryInterval 没 OP 时的重试间隔
const opRetryInterval = 5 * time.Second

// opRetryMax 每轮最多重试几次（6 × 5s = 30s，正好接上下一轮）
const opRetryMax = 6

// startOPWatch 常驻 OP 监控。
//
// 每 30 秒查一次权限：
//   - 有 OP：如果还没播报过，用 /say 播一条，然后继续后续操作
//   - 没 OP：每 5 秒复检一次，最多 6 次；期间一旦拿到就立刻播报
//
// 判断依据优先用服务端推来的权限表（HasOP），拿不到才发探针命令。
func (a *App) startOPWatch() {
	go func() {
		ticker := time.NewTicker(opWatchInterval)
		defer ticker.Stop()
		for {
			select {
			case <-a.opWatchStop:
				return
			case <-ticker.C:
			}
			if a.quitting.Load() {
				return
			}
			if a.conn == nil || a.conn.Dead() {
				continue
			}
			// 导入进行中不插探针命令，免得干扰速率统计
			if a.busy.Load() {
				continue
			}
			if a.checkOPOnce() {
				continue
			}
			// 没权限：每 5 秒重试，最多 6 次
			got := false
			for i := 0; i < opRetryMax; i++ {
				select {
				case <-a.opWatchStop:
					return
				case <-time.After(opRetryInterval):
				}
				if a.conn == nil || a.conn.Dead() {
					break
				}
				if a.checkOPOnce() {
					got = true
					break
				}
			}
			if !got {
				// 这一轮没等到，下一轮 30 秒后再来
				a.opAnnounced.Store(false)
			}
		}
	}()
}

// checkOPOnce 查一次权限；拿到就播报并返回 true。
func (a *App) checkOPOnce() bool {
	if a.conn == nil || a.conn.Dead() {
		return false
	}
	has := false
	if h, known := a.conn.HasOP(); known {
		has = h
	} else {
		// 权限表没推下来，用无害命令探一下
		beforeFail := a.conn.CmdFail()
		beforeEcho := a.conn.CmdEcho()
		_ = a.conn.SendCommand("gamerule sendcommandfeedback false")
		time.Sleep(1200 * time.Millisecond)
		if a.conn.CmdFail() > beforeFail {
			has = false
		} else if a.conn.CmdEcho() > beforeEcho {
			has = true
		} else {
			has = false
		}
	}
	if !has {
		return false
	}
	// 只在状态从「没有」变「有」时播报一次
	if a.opAnnounced.CompareAndSwap(false, true) {
		fmt.Println("  检测到 OP 权限")
		a.announce("已获得OP权限")
	}
	return true
}
