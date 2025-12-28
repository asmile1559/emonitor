package fetch

type ResponseCommon struct {
	Code      int    `json:"code"`
	Message   string `json:"message"`
	Success   bool   `json:"success"`
	Timestamp int64  `json:"timestamp"`
}

type UserLoginResponse struct {
	ResponseCommon
	Result string `json:"result"`
}

type BalanceRecord struct {
	Id         string  `json:"id"`
	LocationId string  `json:"locationId"`
	PowerMoney float64 `json:"powerMoney"`
	RoomName   string  `json:"roomName"`
	TotalMoney float64 `json:"totalMoney"`
	WaterMoney float64 `json:"waterMoney"`
}

type BalanceResult struct {
	CountId          string          `json:"countId"`
	Current          int             `json:"current"`
	MaxLimit         int             `json:"maxLimit"`
	OptimizeCountSql bool            `json:"optimizeCountSql"`
	Orders           []interface{}   `json:"orders"`
	Pages            int             `json:"pages"`
	Records          []BalanceRecord `json:"records"`
	SearchCount      bool            `json:"searchCount"`
	Size             int             `json:"size"`
	Total            int             `json:"total"`
}

type BalanceResponse struct {
	ResponseCommon
	Result BalanceResult `json:"result"`
}

type PowerUsageRecord struct {
	Money      string  `json:"money"`
	Balance    string  `json:"balance"`
	RoomNo     string  `json:"roomNo"`
	Rate       string  `json:"rate"`
	TypeName   string  `json:"typeName"`
	Time       string  `json:"time"`
	DeviceName string  `json:"deviceName"`
	Energy     float64 `json:"energy"`
}

type PowerUsageResult struct {
	CountId          string             `json:"countId"`
	Current          int                `json:"current"`
	MaxLimit         int                `json:"maxLimit"`
	OptimizeCountSql bool               `json:"optimizeCountSql"`
	Orders           []interface{}      `json:"orders"`
	Pages            int                `json:"pages"`
	Records          []PowerUsageRecord `json:"records"`
	SearchCount      bool               `json:"searchCount"`
	Size             int                `json:"size"`
	Total            int                `json:"total"`
}

type PowerUsageResponse struct {
	ResponseCommon
	Result PowerUsageResult `json:"result"`
}

type RechargeRecord struct {
	AvailableBalance  float64 `json:"availableBalance"`
	Balance           float64 `json:"balance"`
	Code              string  `json:"code"`
	CreateBy          string  `json:"createBy"`
	CreateTime        int64   `json:"createTime"`
	DelFlag           int     `json:"delFlag"`
	Id                string  `json:"id"`
	IntoType          int     `json:"intoType"`
	Mode              int     `json:"mode"`
	Money             float64 `json:"money"`
	OperateId         string  `json:"operateId"`
	RechargeName      string  `json:"rechargeName"`
	RechargeTime      int64   `json:"rechargeTime"`
	RechargeType      string  `json:"rechargeType"`
	RechargeTypeTitle string  `json:"rechargeTypeTitle"`
	RemainingSum      float64 `json:"remainingSum"`
	RoomId            string  `json:"roomId"`
	RoomName          string  `json:"roomName"`
	Status            int
	StudentName       string `json:"studentName"`
	Type              int    `json:"type"`
	TypeTitle         string `json:"typeTitle"`
	UpdateBy          string `json:"updateBy"`
	UpdateTime        *int64 `json:"updateTime"`
}

type RechargeRecordResult struct {
	CountId          string           `json:"countId"`
	Current          int              `json:"current"`
	MaxLimit         int              `json:"maxLimit"`
	OptimizeCountSql bool             `json:"optimizeCountSql"`
	Orders           []interface{}    `json:"orders"`
	Pages            int              `json:"pages"`
	Records          []RechargeRecord `json:"records"`
	SearchCount      bool             `json:"searchCount"`
	Size             int              `json:"size"`
	Total            int              `json:"total"`
}

type RechargeRecordResponse struct {
	ResponseCommon
	Result RechargeRecordResult `json:"result"`
}
