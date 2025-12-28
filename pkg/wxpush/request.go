package wxpush

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/asmile1559/emonitor/pkg/apiclient"
	"github.com/asmile1559/emonitor/pkg/storage"
)

type TemplateContent struct {
	Value string `json:"value"`
	Color string `json:"color,omitempty"`
}

func GetWXAccessToken(appID, appSecret string) (string, error) {
	if token, expiresAt, err := storage.GetToken(2); err == nil {
		if time.Now().Before(expiresAt) {
			return token, nil
		}
	}

	client := apiclient.GetHTTPClient()

	req, err := http.NewRequest(
		http.MethodGet,
		FetchAccessTokenAPI.Full(),
		nil,
	)

	if err != nil {
		slog.Error("create fetch wx access token request failed", "error", err)
		return "", err
	}

	q := req.URL.Query()

	q.Set("grant_type", "client_credential")
	q.Set("appid", appID)
	q.Set("secret", appSecret)

	req.URL.RawQuery = q.Encode()

	resp, err := client.Do(req)

	if err != nil {
		slog.Error("fetch wx access token request failed", "error", err)
		return "", err
	}

	defer resp.Body.Close()

	var respData WXAccessTokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&respData); err != nil {
		slog.Error("decode wx access token response failed", "error", err)
		return "", err
	}

	experiesAt := time.Now().Add(time.Duration(respData.ExpiresIn) * time.Second)
	err = storage.SaveToken(2, respData.AccessToken, experiesAt)
	if err != nil {
		slog.Error("save wx access token failed", "error", err)
		return "", err
	}
	return respData.AccessToken, nil
}

func GetWXUserOpenID(token string) ([]string, error) {
	client := apiclient.GetHTTPClient()

	req, err := http.NewRequest(
		http.MethodGet,
		FetchUserOpenIDAPI.Full(),
		nil,
	)

	if err != nil {
		slog.Error("create fetch wx user openid request failed", "error", err)
		return nil, err
	}

	q := req.URL.Query()
	q.Set("access_token", token)
	req.URL.RawQuery = q.Encode()

	resp, err := client.Do(req)

	if err != nil {
		slog.Error("fetch wx user openid request failed", "error", err)
		return nil, err
	}

	defer resp.Body.Close()

	var respData WXFetchUserOpenIDResponse
	if err := json.NewDecoder(resp.Body).Decode(&respData); err != nil {
		slog.Error("decode wx user openid response failed", "error", err)
		return nil, err
	}

	if len(respData.Data.OpenID) == 0 {
		slog.Error("no openid found in wx user openid response")
		return nil, errors.New("no openid found in wx user openid response")
	}

	return respData.Data.OpenID, nil
}

func SendTemplateMessage(token string, openID string, templateID string, url string, title string, data map[string]TemplateContent) error {
	client := apiclient.GetHTTPClient()

	payload := map[string]interface{}{
		"touser":      openID,
		"template_id": templateID,
		"url":         url,
		"title":       title,
		"data":        data,
	}

	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		slog.Error("marshal send template message payload failed", "error", err)
		return err
	}

	req, err := http.NewRequest(
		http.MethodPost,
		SendMessageAPI.Full(),
		bytes.NewBuffer(payloadBytes),
	)

	if err != nil {
		slog.Error("create send template message request failed", "error", err)
		return err
	}

	req.Header.Set("Content-Type", "application/json")

	q := req.URL.Query()
	q.Set("access_token", token)
	req.URL.RawQuery = q.Encode()

	resp, err := client.Do(req)
	if err != nil {
		slog.Error("send template message request failed", "error", err)
		return err
	}
	defer resp.Body.Close()

	var respData map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&respData); err != nil {
		slog.Error("decode send template message response failed", "error", err)
		return err
	}

	if errCode, ok := respData["errcode"].(float64); ok && errCode != 0 {
		slog.Error("send template message failed", "errcode", errCode, "errmsg", respData["errmsg"])
		return errors.New("send template message failed: " + respData["errmsg"].(string))
	}

	return nil
}

func GroupSendTemplateMessage(token string, openIDs []string, templateID string, url string, title string, data map[string]TemplateContent) error {
	for _, openID := range openIDs {
		err := SendTemplateMessage(token, openID, templateID, url, title, data)
		if err != nil {
			slog.Error("send template message to user failed", "openid", openID, "error", err)
			return err
		}
	}
	return nil
}
