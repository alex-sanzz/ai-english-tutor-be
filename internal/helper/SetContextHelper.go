package helper

import "context"

var accessTokenKey = "access_token"

func SetAccessToken(ctx context.Context, accessToken string) context.Context {
	return context.WithValue(ctx, accessTokenKey, accessToken)
}

func GetAccessToken(ctx context.Context) string{
	accessToken, ok := ctx.Value(accessTokenKey).(string)

	if !ok {
		return ""
	}

	return accessToken
}