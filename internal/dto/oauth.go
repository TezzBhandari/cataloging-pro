package dto

type OAuthCallbackRequest struct {
	AuthorizationCode string `json:"code"`
	State             string `json:"state"`
	IP                string `json:"-"`
	UserAgent         string `json:"-"`
}
