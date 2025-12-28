package fetch_test

import (
	"context"
	"testing"

	"github.com/asmile1559/emonitor/pkg/fetch"
)

func TestUserLoginRequest(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		username string
		password string
		want     string
		wantErr  bool
	}{
		{
			name:     "test login",
			username: "",
			password: "",
			want:     "", // replace with actual expected result
			wantErr:  false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotErr := fetch.UserLoginRequest(t.Context(), tt.username, tt.password)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("UserLoginRequest() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("UserLoginRequest() succeeded unexpectedly")
			}
			// TODO: update the condition below to compare got with tt.want.
			if got == "" {
				t.Errorf("UserLoginRequest() got empty result, want %v", tt.want)
			}
			t.Log(got)
		})
	}
}

func TestFetchBalanceRequest(t *testing.T) {
	tests := []struct {
		name    string // description of this test case
		want    *fetch.BalanceRecord
		wantErr bool
	}{
		{
			name:    "test fetch balance",
			want:    nil,
			wantErr: false,
		},
	}
	ctx := context.WithValue(context.Background(), "token", "5d2e08aba0b04e4cacaa632fdb54dffc")
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotErr := fetch.FetchBalanceRequest(ctx)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("FetchBalanceRequest() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("FetchBalanceRequest() succeeded unexpectedly")
			}
			t.Logf("Room: %s, balance: %f", got.RoomName, got.PowerMoney)
		})
	}
}

func TestGetBalanceDetailsRequest(t *testing.T) {
	tests := []struct {
		name    string // description of this test case
		want    []fetch.PowerUsageRecord
		wantErr bool
	}{
		{
			name:    "test get balance details",
			want:    nil,
			wantErr: false,
		},
	}
	ctx := context.WithValue(context.Background(), "token", "")
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotErr := fetch.FetchBalanceDetailsRequest(ctx, 5, "2025-12-27", "2025-12-27")
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("FetchBalanceDetailsRequest() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("FetchBalanceDetailsRequest() succeeded unexpectedly")
			}
			t.Logf("Got %d balance details records", len(got))
		})
	}
}

func TestFetchRechargeRecordsRequest(t *testing.T) {
	tests := []struct {
		name    string // description of this test case
		want    []fetch.RechargeRecord
		wantErr bool
	}{
		{
			name:    "test fetch recharge records",
			want:    []fetch.RechargeRecord{},
			wantErr: false,
		},
	}

	ctx := context.WithValue(context.Background(), "token", "")
	ctx = context.WithValue(ctx, "startDate", "2025-12-25")
	ctx = context.WithValue(ctx, "endDate", "2025-12-27")

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotErr := fetch.FetchRechargeRecordsRequest(ctx, 5)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("FetchRechargeRecordsRequest() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("FetchRechargeRecordsRequest() succeeded unexpectedly")
			}
			t.Logf("Got %d recharge records", len(got))
		})
	}
}
