package wxpush_test

import (
	"testing"

	"github.com/asmile1559/emonitor/pkg/storage"
	"github.com/asmile1559/emonitor/pkg/wxpush"
)

func TestGetWXAccessToken(t *testing.T) {
	storage.InitDB("monitor.db")

	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		appID     string
		appSecret string
		want      string
		wantErr   bool
	}{
		{
			name:      "Valid credentials",
			appID:     "",
			appSecret: "",
			want:      "",
			wantErr:   false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotErr := wxpush.GetWXAccessToken(tt.appID, tt.appSecret)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("GetWXAccessToken() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("GetWXAccessToken() succeeded unexpectedly")
			}
			// TODO: update the condition below to compare got with tt.want.
			if true {
				t.Errorf("GetWXAccessToken() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGetWXUserOpenID(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		token   string
		want    []string
		wantErr bool
	}{
		{
			name:    "Valid token",
			token:   "",
			want:    nil,
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotErr := wxpush.GetWXUserOpenID(tt.token)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("GetWXUserOpenID() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("GetWXUserOpenID() succeeded unexpectedly")
			}
			// TODO: update the condition below to compare got with tt.want.
			if true {
				t.Errorf("GetWXUserOpenID() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSendTemplateMessage(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		token      string
		openID     string
		templateID string
		url        string
		title      string
		data       map[string]wxpush.TemplateContent
		wantErr    bool
	}{
		{
			name:       "Valid parameters",
			token:      "",
			openID:     "",
			templateID: "",
			url:        "",
			title:      "测试消息",
			data: map[string]wxpush.TemplateContent{
				"name": {
					Value: "测试用户",
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotErr := wxpush.SendTemplateMessage(tt.token, tt.openID, tt.templateID, tt.url, tt.title, tt.data)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("SendTemplateMessage() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("SendTemplateMessage() succeeded unexpectedly")
			}
		})
	}
}
