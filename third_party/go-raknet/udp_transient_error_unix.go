//go:build !windows

package raknet

import (
	"errors"
	"syscall"
)

// isTransientUDPReadError returns true for read errors on connected UDP sockets
// commonly caused by ICMP errors. These may be due to lossy client networks or
// normal transient conditions, and are safe to retry during the handshake.
func isTransientUDPReadError(err error) bool {
	if err == nil {
		return false
	}
	var errno syscall.Errno
	if errors.As(err, &errno) {
		switch errno {
		case syscall.ECONNREFUSED, syscall.EHOSTUNREACH, syscall.ENETUNREACH, syscall.ECONNRESET:
			return true
		case syscall.EMSGSIZE:
			// "message too long"：某个 UDP 数据报比读缓冲区大。
			// MTU 探测阶段服务端的回包偶尔会超过 1492，属于正常噪声，
			// 重试一次就好，不该当成致命错误（实测第一拨号会偶发失败一次）。
			return true
		}
	}
	return false
}
