package scheduler

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"github.com/asmile1559/emonitor/pkg/fetch"
	"github.com/asmile1559/emonitor/pkg/storage"
	"github.com/asmile1559/emonitor/pkg/wxpush"
)

func StartScheduler(username, password string) {
	ticker := time.NewTicker(30 * time.Minute)
	go func() {
		runTask(username, password)

		for range ticker.C {
			runTask(username, password)
		}
	}()
}

func StartWxPushScheduler(appID, appSecret, templateID string, url string) {
	now := time.Now()
	nextRun := time.Date(now.Year(), now.Month(), now.Day(), 21, 0, 0, 0, now.Location())
	if now.After(nextRun) {
		nextRun = nextRun.Add(24 * time.Hour)
	}
	duration := nextRun.Sub(now)

	ticker := time.NewTicker(24 * time.Hour)
	time.AfterFunc(duration, func() {
		runWxPushTask(appID, appSecret, templateID, url)
		ticker.Reset(24 * time.Hour)
	})
	go func() {
		for range ticker.C {
			runWxPushTask(appID, appSecret, templateID, url)
		}
	}()
}

func runWxPushTask(appID, appSecret, templateID string, url string) {
	slog.Info("Starting wxpush task at 21:00")

	// 获取微信access token
	token, err := wxpush.GetWXAccessToken(appID, appSecret)
	if err != nil {
		slog.Error("Failed to get wx access token", "error", err)
		return
	}

	openIDs, err := wxpush.GetWXUserOpenID(token)
	if err != nil {
		slog.Error("Failed to get wx user open IDs", "error", err)
		return
	}

	// 获取今天的用电记录
	today := time.Now().Format("2006-01-02")
	records, err := storage.GetPowerUsageRecords(today)
	if err != nil {
		slog.Error("Failed to get power usage records for wxpush", "error", err)
		return
	}

	if len(records) == 0 {
		slog.Info("No power usage records for today, skipping wxpush")
		return
	}

	calc := func(money string, rate string) float64 {
		m, err := strconv.ParseFloat(money, 64)
		if err != nil {
			return 0.0
		}
		r, err := strconv.ParseFloat(rate, 64)
		if err != nil {
			return 0.0
		}
		return m * r
	}
	totalEnergy := records[0].Energy
	cost := calc(records[0].Money, records[0].Rate)
	for _, r := range records[1:] {
		totalEnergy += r.Energy
		cost += calc(r.Money, r.Rate)
	}

	balance, _ := strconv.ParseFloat(records[len(records)-1].Balance, 64)
	data := map[string]wxpush.TemplateContent{
		"top":     {Value: "今日用电报告", Color: "#173177"},
		"roomNo":  {Value: records[0].RoomNo, Color: "#173177"},
		"energy":  {Value: fmt.Sprintf("%.2f 度", totalEnergy), Color: "#173177"},
		"cost":    {Value: fmt.Sprintf("¥ %.2f 元", cost), Color: "#173177"},
		"balance": {Value: fmt.Sprintf("剩余 ¥ %.2f 元", balance), Color: "#173177"},
	}

	err = wxpush.GroupSendTemplateMessage(token, openIDs, templateID, url, "用电提醒", data)
	if err != nil {
		slog.Error("Failed to send wxpush messages", "error", err)
	} else {
		slog.Info("Wxpush messages sent successfully", "count", len(openIDs))
	}
}

func runTask(username, password string) {
	slog.Info("Starting scheduled task: Fetching power usage data...")

	ctx := context.Background()

	records, err := FetchPowerUsageWithToken(ctx, username, password, 2)
	if err != nil {
		slog.Error("Scheduler fetch failed", "error", err)
		return
	}

	// 只保留最近的两个日志
	if len(records) > 2 {
		records = records[len(records)-2:]
	}

	if err := storage.SavePowerUsageRecords(records); err != nil {
		slog.Error("Scheduler save failed", "error", err)
		return
	}

	slog.Info("Scheduled task completed", "saved_records", len(records))
}

func FetchPowerUsageWithToken(ctx context.Context, username, password string, count int) ([]fetch.PowerUsageRecord, error) {
	token, expiresAt, err := storage.GetToken(1)
	if err != nil || time.Now().After(expiresAt) {
		token, err = fetch.UserLoginRequest(ctx, username, password)
		if err != nil {
			return nil, err
		}
		expiresAt = time.Now().Add(24 * time.Hour)
		err = storage.SaveToken(1, token, expiresAt)
		if err != nil {
			slog.Error("Failed to save token", "error", err)
		}
	}

	reqCtx := context.WithValue(ctx, "token", token)

	endDate := time.Now()
	startDate := endDate.AddDate(0, 0, -1)
	startDateStr := startDate.Format("2006-01-02")
	endDateStr := endDate.Format("2006-01-02")

	records, err := fetch.FetchBalanceDetailsRequest(reqCtx, count, startDateStr, endDateStr)
	if err != nil {
		token, err = fetch.UserLoginRequest(ctx, username, password)
		if err != nil {
			return nil, err
		}
		expiresAt = time.Now().Add(1 * time.Hour)
		err = storage.SaveToken(1, token, expiresAt)
		if err != nil {
			slog.Error("Failed to save token", "error", err)
		}
		reqCtx = context.WithValue(ctx, "token", token)
		records, err = fetch.FetchBalanceDetailsRequest(reqCtx, count, startDateStr, endDateStr)
		if err != nil {
			return nil, err
		}
	}

	return records, nil
}
