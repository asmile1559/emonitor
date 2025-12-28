package wxpush

type API string

const baseURL = "https://api.weixin.qq.com/cgi-bin"

const (
	FetchAccessTokenAPI API = "/token"
	FetchUserOpenIDAPI  API = "/user/get"
	SendMessageAPI      API = "/message/template/send"
)

func (api API) Full() string {
	return baseURL + string(api)
}
