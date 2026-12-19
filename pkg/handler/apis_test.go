package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	"github.com/narasux/goblog/pkg/common/ctxkey"
	"github.com/narasux/goblog/pkg/envs"
	"github.com/narasux/goblog/pkg/model"
)

func TestApproveCommentRequiresAdmin(t *testing.T) {
	gin.SetMode(gin.TestMode)

	originalInteractionEnabled := envs.InteractionEnabled
	originalAdminID := envs.AdminGithubID
	t.Cleanup(func() {
		envs.InteractionEnabled = originalInteractionEnabled
		envs.AdminGithubID = originalAdminID
	})

	envs.AdminGithubID = "1"
	tests := []struct {
		name               string
		interactionEnabled bool
		user               *model.User
		wantStatus         int
	}{
		{
			name:               "interaction disabled",
			interactionEnabled: false,
			user:               &model.User{ID: 1, GithubID: 1, Username: "alice"},
			wantStatus:         http.StatusForbidden,
		},
		{
			name:               "not logged in",
			interactionEnabled: true,
			user:               nil,
			wantStatus:         http.StatusUnauthorized,
		},
		{
			name:               "not admin",
			interactionEnabled: true,
			user:               &model.User{ID: 2, GithubID: 2, Username: "alice"},
			wantStatus:         http.StatusForbidden,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			envs.InteractionEnabled = tt.interactionEnabled

			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequest(http.MethodPost, "/apis/comments/1/approve", nil)
			c.Params = gin.Params{{Key: "id", Value: "1"}}
			if tt.user != nil {
				c.Set(ctxkey.LoginUser, tt.user)
			}

			ApproveComment(c)

			assert.Equal(t, tt.wantStatus, w.Code)
		})
	}
}
