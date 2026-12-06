package main

// 导入任务的后台化与控制（新增 `stop`、`test` 两个命令的基础设施）。
//
// 背景：原来的 load/load1 是**同步**跑的，一跑起来 REPL 就被占住，
// 想中途打个命令（比如 /tp、/gamerule）都打不进去，更不能中途停。
// 这里把导入挪到后台 goroutine，REPL 继续读输入：
//   · 输入以 "/" 开头的行 → 直接当 MC 命令发出去（原有逻辑不变）
//   · 输入 stop           → 取消这次导入（机器人连接不受影响，仍在游戏里）
//   · 导入跑完/被停        → 自动清理状态，可以马上再开始下一次

import (
	"context"
	"fmt"
	"sync"
)

var (
	impMu     sync.Mutex
	impCtx    context.Context
	impCancel context.CancelFunc
	impActive bool
	impName   string
)

// importRunning 是否有导入在跑（给 stop/status 用）
func importRunning() bool {
	impMu.Lock()
	defer impMu.Unlock()
	return impActive
}

// startImport 把一次导入放到后台跑，立刻把 REPL 还给用户。
func (a *App) startImport(name string, fn func() error) {
	impMu.Lock()
	if impActive {
		cur := impName
		impMu.Unlock()
		fmt.Printf("  ⚠ 已有导入在进行（%s）；先输入 stop 再开新的\n", cur)
		return
	}
	impCtx, impCancel = context.WithCancel(context.Background())
	impActive = true
	impName = name
	impMu.Unlock()

	fmt.Printf("  ▶ 导入已在后台开始（%s）；输入 /命令 可照常执行，输入 stop 可中止\n", name)

	go func() {
		defer func() {
			impMu.Lock()
			impActive = false
			impCtx = nil
			impCancel = nil
			impName = ""
			impMu.Unlock()
		}()
		if err := fn(); err != nil {
			fmt.Println("  ✘ 导入中止：" + err.Error())
			return
		}
		fmt.Println("  ✔ 导入结束")
	}()
}

// stopImport 中止正在进行的导入。机器人连接与游戏内状态不受影响。
func (a *App) stopImport() {
	impMu.Lock()
	active := impActive
	name := impName
	cancel := impCancel
	impMu.Unlock()
	if !active || cancel == nil {
		fmt.Println("  当前没有正在进行的导入")
		return
	}
	fmt.Printf("  ■ 正在中止导入（%s）…\n", name)
	cancel()
	fmt.Println("  ■ 已发送中止信号；机器人仍在游戏内，连接不受影响")
}
