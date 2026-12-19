package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Masterminds/sprig/v3"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	"github.com/narasux/goblog/pkg/common/ctxkey"
	"github.com/narasux/goblog/pkg/envs"
	"github.com/narasux/goblog/pkg/model"
)

func TestGetPendingCommentsPageRequiresAdmin(t *testing.T) {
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
	}{
		{
			name:               "not logged in",
			interactionEnabled: true,
			user:               nil,
		},
		{
			name:               "not admin",
			interactionEnabled: true,
			user:               &model.User{ID: 2, GithubID: 2, Username: "alice"},
		},
		{
			name:               "interaction disabled",
			interactionEnabled: false,
			user:               &model.User{ID: 1, GithubID: 1, Username: "admin"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			envs.InteractionEnabled = tt.interactionEnabled

			router := gin.New()
			router.SetFuncMap(sprig.FuncMap())
			router.LoadHTMLGlob("../../templates/webfe/*")
			router.GET("/admin/comments", func(c *gin.Context) {
				if tt.user != nil {
					c.Set(ctxkey.LoginUser, tt.user)
				}
				GetPendingCommentsPage(c)
			})

			w := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/admin/comments", nil)
			router.ServeHTTP(w, req)

			assert.Equal(t, http.StatusNotFound, w.Code)
		})
	}
}
