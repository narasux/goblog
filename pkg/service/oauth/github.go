package oauth

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/pkg/errors"

	"github.com/narasux/goblog/pkg/envs"
)

const (
	githubAuthorizeURL = "https://github.com/login/oauth/authorize"

	// 单次请求超时。国内机房访问 github.com 偶尔会非常慢，10s 偏紧，适当放宽。
	oauthHTTPTimeout = 15 * time.Second
	// 网络层错误（DNS/连接/TLS/代理失败）时的最大尝试次数
	oauthMaxAttempts = 2
	// 错误信息中最多携带的响应体长度，避免把大段 HTML 写进日志
	maxErrorBodyLength = 512
)

// 提取为变量，便于测试时替换为 httptest 地址
var (
	githubTokenURL   = "https://github.com/login/oauth/access_token"
	githubUserAPIURL = "https://api.github.com/user"
	// 重试间隔
	oauthRetryDelay = 500 * time.Millisecond
)

// 复用同一个 Client（nil Transport 会使用 http.DefaultTransport，
// 因此支持通过 HTTPS_PROXY / HTTP_PROXY / NO_PROXY 环境变量走代理）
var oauthHTTPClient = &http.Client{Timeout: oauthHTTPTimeout}

// GitHubUser GitHub 用户信息
type GitHubUser struct {
	ID        int64  `json:"id"`
	Login     string `json:"login"`
	Email     string `json:"email"`
	AvatarURL string `json:"avatar_url"`
}

// GitHubTokenResponse GitHub OAuth Token 响应
type GitHubTokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	Scope       string `json:"scope"`
	Error       string `json:"error"`
	ErrorDesc   string `json:"error_description"`
}

// GetAuthorizeURL 获取 GitHub 授权 URL
func GetAuthorizeURL(state string) string {
	params := url.Values{
		"client_id":    {envs.GithubClientID},
		"redirect_uri": {envs.GithubCallbackURL},
		"scope":        {"read:user user:email"},
		"state":        {state},
	}
	return fmt.Sprintf("%s?%s", githubAuthorizeURL, params.Encode())
}

// ExchangeToken 用 code 换取 access_token。
// 只对网络层错误重试；GitHub 明确返回的业务错误（如 bad_verification_code）不重试。
// 若第一次请求其实已被 GitHub 消费，重试只会得到 bad_verification_code，不会产生额外副作用。
func ExchangeToken(ctx context.Context, code string) (string, error) {
	var lastErr error
	for attempt := 1; attempt <= oauthMaxAttempts; attempt++ {
		accessToken, retryable, err := exchangeTokenOnce(ctx, code)
		if err == nil {
			return accessToken, nil
		}
		lastErr = err
		if !retryable || attempt == oauthMaxAttempts {
			break
		}
		select {
		case <-ctx.Done():
			return "", lastErr
		case <-time.After(oauthRetryDelay):
		}
	}
	return "", lastErr
}

func exchangeTokenOnce(ctx context.Context, code string) (string, bool, error) {
	data := url.Values{
		"client_id":     {envs.GithubClientID},
		"client_secret": {envs.GithubClientSecret},
		"code":          {code},
		"redirect_uri":  {envs.GithubCallbackURL},
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, githubTokenURL, strings.NewReader(data.Encode()))
	if err != nil {
		return "", false, errors.Wrap(err, "create token request")
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "goblog")

	resp, err := oauthHTTPClient.Do(req)
	if err != nil {
		// DNS 失败、连接超时、TLS 握手失败、代理不可用等网络层错误，可以重试
		return "", true, errors.Wrap(err, "exchange token")
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", false, errors.Wrap(err, "read token response")
	}

	var tokenResp GitHubTokenResponse
	if err = json.Unmarshal(body, &tokenResp); err != nil {
		return "", false, errors.Errorf("parse token response (status %d): %s: %s",
			resp.StatusCode, err.Error(), errorBodySnippet(body))
	}

	if tokenResp.Error != "" {
		return "", false, errors.Errorf("github oauth error: %s - %s", tokenResp.Error, tokenResp.ErrorDesc)
	}
	if resp.StatusCode != http.StatusOK {
		return "", false, errors.Errorf("github oauth returned status %d: %s", resp.StatusCode, errorBodySnippet(body))
	}
	if tokenResp.AccessToken == "" {
		return "", false, errors.Errorf("github oauth returned empty access_token: %s", errorBodySnippet(body))
	}

	return tokenResp.AccessToken, false, nil
}

// GetUserInfo 获取 GitHub 用户信息。同样只对网络层错误重试。
func GetUserInfo(ctx context.Context, accessToken string) (*GitHubUser, error) {
	var lastErr error
	for attempt := 1; attempt <= oauthMaxAttempts; attempt++ {
		user, retryable, err := getUserInfoOnce(ctx, accessToken)
		if err == nil {
			return user, nil
		}
		lastErr = err
		if !retryable || attempt == oauthMaxAttempts {
			break
		}
		select {
		case <-ctx.Done():
			return nil, lastErr
		case <-time.After(oauthRetryDelay):
		}
	}
	return nil, lastErr
}

func getUserInfoOnce(ctx context.Context, accessToken string) (*GitHubUser, bool, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, githubUserAPIURL, nil)
	if err != nil {
		return nil, false, errors.Wrap(err, "create user info request")
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", accessToken))
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "goblog")

	resp, err := oauthHTTPClient.Do(req)
	if err != nil {
		return nil, true, errors.Wrap(err, "get user info")
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, false, errors.Wrap(err, "read user info response")
	}

	if resp.StatusCode != http.StatusOK {
		return nil, false, errors.Errorf("github api returned status %d: %s", resp.StatusCode, errorBodySnippet(body))
	}

	var user GitHubUser
	if err = json.Unmarshal(body, &user); err != nil {
		return nil, false, errors.Errorf("parse user info (status %d): %s: %s",
			resp.StatusCode, err.Error(), errorBodySnippet(body))
	}

	return &user, false, nil
}

// errorBodySnippet 截断响应体，用于错误信息，避免日志被大段 HTML 撑爆。
func errorBodySnippet(body []byte) string {
	s := strings.TrimSpace(string(body))
	if len(s) > maxErrorBodyLength {
		s = s[:maxErrorBodyLength] + "..."
	}
	return s
}
