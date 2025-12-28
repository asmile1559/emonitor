package fetch

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/asmile1559/emonitor/pkg/apiclient"
)

func UserLoginRequest(ctx context.Context, username, password string) (string, error) {

	client := apiclient.GetHTTPClient()

	data := url.Values{}
	data.Set("username", username)
	data.Set("password", password)

	payload := strings.NewReader(data.Encode())
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		UserLoginAPI.Full(),
		payload,
	)
	if err != nil {
		slog.Error("create user login request failed", "error", err)
		return "", err
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", apiclient.UserAgent)

	resp, err := client.Do(req)
	if err != nil {
		slog.Error("user login request failed", "error", err)
		return "", err
	}

	defer resp.Body.Close()

	var respData UserLoginResponse
	if err := json.NewDecoder(resp.Body).Decode(&respData); err != nil {
		slog.Error("decode user login response failed", "error", err)
	}

	if respData.Code != 200 {
		slog.Error("user login failed", "code", respData.Code, "message", respData.Message)
		return "", err
	}

	return respData.Result, nil
}

func FetchBalanceRequest(ctx context.Context) (*BalanceRecord, error) {

	client := apiclient.GetHTTPClient()

	params := url.Values{}
	params.Set("current", "1")
	params.Set("pageSize", "10")

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		BalanceAPI.Full(),
		nil,
	)

	if err != nil {
		slog.Error("create get balance request failed", "error", err)
		return nil, err
	}

	token, ok := ctx.Value("token").(string)

	if !ok {
		slog.Error("no access token found in context")
		return nil, errors.New("no access token found in context")
	}

	q := req.URL.Query()
	q.Set("pageNumber", "1")
	q.Set("pageSize", "10")

	req.URL.RawQuery = q.Encode()

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", apiclient.UserAgent)
	req.Header.Set("accessToken", token)

	resp, err := client.Do(req)
	if err != nil {
		slog.Error("get balance request failed", "error", err)
		return nil, err
	}

	defer resp.Body.Close()
	var respData BalanceResponse
	if err := json.NewDecoder(resp.Body).Decode(&respData); err != nil {
		slog.Error("decode get balance response failed", "error", err)
		return nil, err
	}

	if respData.Code != 200 {
		slog.Error("get balance failed", "code", respData.Code, "message", respData.Message)
		return nil, err
	}

	records := respData.Result.Records
	if len(records) == 0 {
		slog.Error("no balance records found")
		return nil, errors.New("no balance records found")
	}

	record := records[0]

	return &record, nil
}

func FetchBalanceDetailsRequest(ctx context.Context, count int, startDate string, endDate string) ([]PowerUsageRecord, error) {

	client := apiclient.GetHTTPClient()

	data := url.Values{}
	data.Set("pageNumber", "1")
	data.Set("pageSize", strconv.Itoa(count))
	data.Set("type", "2")
	data.Set("locationId", "")
	data.Set("startDate", startDate)
	data.Set("endDate", endDate)

	pagload := strings.NewReader(data.Encode())

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		BalanceDetailsAPI.Full(),
		pagload,
	)

	if err != nil {
		slog.Error("create get balance details request failed", "error", err)
		return nil, err
	}

	token, ok := ctx.Value("token").(string)
	if !ok {
		slog.Error("no access token found in context")
		return nil, errors.New("no access token found in context")
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", apiclient.UserAgent)
	req.Header.Set("accessToken", token)

	resp, err := client.Do(req)
	if err != nil {
		slog.Error("get balance details request failed", "error", err)
		return nil, err
	}

	defer resp.Body.Close()
	var respData PowerUsageResponse
	if err := json.NewDecoder(resp.Body).Decode(&respData); err != nil {
		slog.Error("decode get balance details response failed", "error", err)
		return nil, err
	}
	if respData.Code != 200 {
		slog.Error("get balance details failed", "code", respData.Code, "message", respData.Message)
		return nil, errors.New("get balance details failed")
	}

	for _, record := range respData.Result.Records {
		slog.Info("power usage record", "time", record.Time, "money", record.Money, "balance", record.Balance, "roomNo", record.RoomNo)
	}

	return respData.Result.Records, nil
}

func FetchRechargeRecordsRequest(ctx context.Context, count int) ([]RechargeRecord, error) {

	client := apiclient.GetHTTPClient()

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		RechargeRecordAPI.Full(),
		nil,
	)

	if err != nil {
		slog.Error("create get recharge records request failed", "error", err)
		return nil, err
	}

	token, ok := ctx.Value("token").(string)
	if !ok {
		slog.Error("no access token found in context")
		return nil, errors.New("no access token found in context")
	}

	req.Header.Set("accessToken", token)
	req.Header.Set("User-Agent", apiclient.UserAgent)

	q := req.URL.Query()
	q.Set("pageNumber", "1")
	q.Set("pageSize", strconv.Itoa(count))
	q.Set("type", "2")

	startDate, ok := ctx.Value("startDate").(string)
	if !ok {
		slog.Error("no start date found in context")
		return nil, errors.New("no start date found in context")
	}
	endDate, ok := ctx.Value("endDate").(string)
	if !ok {
		slog.Error("no end date found in context")
		return nil, errors.New("no end date found in context")
	}

	q.Set("startDate", startDate)
	q.Set("endDate", endDate)
	req.URL.RawQuery = q.Encode()

	resp, err := client.Do(req)
	if err != nil {
		slog.Error("get recharge records request failed", "error", err)
		return nil, err
	}

	defer resp.Body.Close()
	var respData RechargeRecordResponse
	if err := json.NewDecoder(resp.Body).Decode(&respData); err != nil {
		slog.Error("decode get recharge records response failed", "error", err)
		return nil, err
	}
	if respData.Code != 200 {
		slog.Error("get recharge records failed", "code", respData.Code, "message", respData.Message)
		return nil, errors.New("get recharge records failed")
	}

	for _, record := range respData.Result.Records {
		slog.Info("recharge record", "time", record.RechargeTime, "money", record.Money, "balance", record.Balance, "roomId", record.RoomId)
	}

	return respData.Result.Records, nil
}
