package handlers

import (
	"context"
	"sort"
	"strings"
	"sync"
	"time"
)

// 批量转发去重：同一发送者 + 同一目标会话 + 同一批源消息，在 TTL 内只处理一次。
// 用于挡住客户端超时自动重试造成的重复转发。进程内存实现，重启后清空。
const forwardClaimTTL = 5 * time.Minute

var (
	forwardClaimMu sync.Mutex
	forwardClaims  = map[string]time.Time{}
)

func forwardClaimKey(senderID, targetChatID string, srcMsgIDs []string) string {
	ids := append([]string(nil), srcMsgIDs...)
	sort.Strings(ids)
	return senderID + "|" + targetChatID + "|" + strings.Join(ids, ",")
}

// forwardTryClaim 占位成功返回 true；未过期的占位已存在返回 false
func forwardTryClaim(key string) bool {
	now := time.Now()
	forwardClaimMu.Lock()
	defer forwardClaimMu.Unlock()
	if len(forwardClaims) > 5000 {
		for k, t := range forwardClaims {
			if !t.After(now) {
				delete(forwardClaims, k)
			}
		}
	}
	if t, ok := forwardClaims[key]; ok && t.After(now) {
		return false
	}
	forwardClaims[key] = now.Add(forwardClaimTTL)
	return true
}

func forwardRelease(key string) {
	forwardClaimMu.Lock()
	delete(forwardClaims, key)
	forwardClaimMu.Unlock()
}

// forwardWorkCtx 转发的执行上下文：不随客户端断开而取消，避免写到一半被中断
func forwardWorkCtx() context.Context {
	return context.Background()
}
