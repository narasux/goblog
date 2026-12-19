package auth

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/narasux/goblog/pkg/envs"
	"github.com/narasux/goblog/pkg/model"
)

func TestIsAdmin(t *testing.T) {
	original := envs.AdminGithubID
	t.Cleanup(func() {
		envs.AdminGithubID = original
	})

	user := &model.User{GithubID: 12345, Username: "Alice"}

	envs.AdminGithubID = ""
	assert.False(t, IsAdmin(user))
	assert.False(t, IsAdmin(nil))
	assert.False(t, IsAdmin(&model.User{GithubID: 0, Username: "Alice"}))

	envs.AdminGithubID = " 12345 "
	assert.True(t, IsAdmin(user))
	// 用户名相同或修改用户名都不能影响判断，只看不可变的 GitHub 数字 ID
	assert.True(t, IsAdmin(&model.User{GithubID: 12345, Username: "renamed"}))
	assert.False(t, IsAdmin(&model.User{GithubID: 54321, Username: "Alice"}))

	envs.AdminGithubID = "not-a-number"
	assert.False(t, IsAdmin(user))
}
