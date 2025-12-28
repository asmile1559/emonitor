package fetch

type API string

const baseURL = "https://zf.zhongkeqizhi.cn:9000/xboot"

const (
	UserLoginAPI API = "/auth/login"
	UserInfoAPI  API = "/user/info"

	BalanceAPI        API = "/goodits/count/getBalance"
	RechargeRecordAPI API = "/goodits/count/rechargeRecord"

	BalanceDetailsAPI API = "/goodits/room/pageBalanceDetails"
)

func (api API) Full() string {
	return baseURL + string(api)
}
