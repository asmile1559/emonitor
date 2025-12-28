package main

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/asmile1559/emonitor/pkg/fetch"
	"github.com/asmile1559/emonitor/pkg/scheduler"
	"github.com/asmile1559/emonitor/pkg/storage"
	"github.com/gin-gonic/gin"
	"gopkg.in/natefinch/lumberjack.v2"
)

type PageData struct {
	SelectedDate string
	Records      []fetch.PowerUsageRecord
	RecordsJSON  string
	Error        string
}

func main() {
	// 设置日志rotate
	logFile := &lumberjack.Logger{
		Filename:   "emonitor.log",
		MaxSize:    10, // MB
		MaxBackups: 3,
		MaxAge:     28, // days
		Compress:   true,
	}
	logger := slog.New(slog.NewJSONHandler(logFile, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)

	username := os.Getenv("MONITOR_USERNAME")
	password := os.Getenv("MONITOR_PASSWORD")

	if username == "" || password == "" {
		slog.Warn("MONITOR_USERNAME or MONITOR_PASSWORD environment variables are not set.")
		return
	}

	wxAppID := os.Getenv("WX_APP_ID")
	wxAppSecret := os.Getenv("WX_APP_SECRET")
	wxTemplateID := os.Getenv("WX_TEMPLATE_ID")
	url := os.Getenv("SERVER_URL")

	if wxAppID == "" || wxAppSecret == "" || wxTemplateID == "" || url == "" {
		slog.Warn("WX_APP_ID, WX_APP_SECRET, WX_TEMPLATE_ID or SERVER_URL environment variables are not set.")
		return
	}

	storage.InitDB("monitor.db")

	scheduler.StartScheduler(username, password)
	scheduler.StartWxPushScheduler(wxAppID, wxAppSecret, wxTemplateID, url)

	r := gin.Default()

	r.LoadHTMLFiles("webpage/index.html")

	r.GET("/dates", func(c *gin.Context) {
		dates, err := storage.GetAvailableDates()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"dates": dates})
	})

	r.GET("/", func(c *gin.Context) {
		selectedDate := c.Query("date")
		if selectedDate == "" {
			selectedDate = time.Now().Format("2006-01-02")
		}

		var records []fetch.PowerUsageRecord
		var err error
		var errorMsg string

		records, err = storage.GetPowerUsageRecords(selectedDate)
		if err != nil {
			slog.Error("Load from database failed", "error", err)
			errorMsg = "读取本地数据失败"
		}

		if len(records) == 0 && username != "" && password != "" {
			ctx := context.Background()
			ctx = context.WithValue(ctx, "startDate", selectedDate)
			ctx = context.WithValue(ctx, "endDate", selectedDate)

			records, err = scheduler.FetchPowerUsageWithToken(ctx, username, password, 100)
			if err != nil {
				slog.Error("Fetch data failed", "error", err)
				errorMsg += " | 获取远程数据失败"
			} else {
				if err := storage.SavePowerUsageRecords(records); err != nil {
					slog.Error("Failed to save records to database", "error", err)
				}
			}
		}

		recordsJSON, err := json.Marshal(records)
		if err != nil {
			slog.Error("Failed to marshal records to JSON", "error", err)
			recordsJSON = []byte("[]")
		}

		c.HTML(http.StatusOK, "index.html", PageData{
			SelectedDate: selectedDate,
			Records:      records,
			RecordsJSON:  string(recordsJSON),
			Error:        errorMsg,
		})
	})

	slog.Info("Server starting on http://localhost:8080")
	if err := r.Run(":8080"); err != nil {
		slog.Error("Server failed to start", "error", err)
		os.Exit(1)
	}
}
