package auth

import (
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/narasux/goblog/pkg/common/ctxkey"
	"github.com/narasux/goblog/pkg/envs"
	"github.com/narasux/goblog/pkg/model"
)

// InteractionDisabledMsg 交互功能关闭时的提示文案
const InteractionDisabledMsg = "交互功能暂未开放"

// IsInteractionEnabled 是否启用交互功能（登录与评论，由 INTERACTION_ENABLED 控制）
func IsInteractionEnabled() bool {
	return envs.InteractionEnabled
}

// GetLoginUser 从 Context 获取当前登录用户
func GetLoginUser(c *gin.Context) *model.User {
	if user, exists := c.Get(ctxkey.LoginUser); exists && user != nil {
		return user.(*model.User)
	}
	return nil
}

// IsAdmin 判断用户是否为评论审核管理员
// 管理员由服务端环境变量 ADMIN_GITHUB_ID 配置的 GitHub 数字用户 ID 判断。
// 数字 ID 不会随 GitHub 用户名修改而变化，也不像用户名那样可能被重新注册。
func IsAdmin(user *model.User) bool {
	if user == nil || user.GithubID <= 0 {
		return false
	}
	adminID := strings.TrimSpace(envs.AdminGithubID)
	return adminID != "" && adminID == strconv.FormatInt(user.GithubID, 10)
}
