package redis

import (
	"github.com/kickastone/gochat/pkg/zlog"
)

func AddSession(sendID, sessionID string, sessionInfo string) bool {
	err := redisClient.HSet(ctx, "session_list_"+sendID, sessionID, sessionInfo).Err()
	if err != nil {
		zlog.Errorf("Redis create session failed: %v", err)
		return false
	}
	return true
}

func GetSessionList(sendID string) map[string]string {
	sessionListInfo, err := redisClient.HGetAll(ctx, "session_list_"+sendID).Result()
	if err != nil {
		zlog.Errorf("Redis get sessionList failed: %v", err)
	}
	return sessionListInfo
}

func GetSession(sendID, sessionID string) string {
	sessionInfo, err := redisClient.HGet(ctx, "session_list_"+sendID, sessionID).Result()
	if err != nil {
		zlog.Errorf("Redis get session failed: %v", err)
		return ""
	}
	return sessionInfo
}

func DeleteSessionList(sendID string) {
	err := redisClient.HDel(ctx, "session_list_"+sendID).Err()
	if err != nil {
		zlog.Errorf("Redis delete session failed: %v", err)
	}
}

func DeleteSession(sendID, sessionID string) {
	err := redisClient.HDel(ctx, "session_list_"+sendID, sessionID).Err()
	if err != nil {
		zlog.Errorf("Redis delete session failed: %v", err)
	}
}
