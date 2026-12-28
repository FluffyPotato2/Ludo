package key

import "LudoLauncher/api"

type KeyService struct{}

func CreateAuthClient() *api.Client {
	sessionToken, refreshToken, err := LoadTokens()
	if err != nil {
		return api.NewClient()
	}
	return api.NewClientWithTokens(sessionToken, refreshToken)
}
