package handler

import (
	"github.com/gin-gonic/gin"

	"github.com/narasux/goblog/pkg/common/auth"
	"github.com/narasux/goblog/pkg/logging"
	"github.com/narasux/goblog/pkg/service/comment"
)

// commonPageData 返回页面公共模板数据
func commonPageData(c *gin.Context) gin.H {
	user := auth.GetLoginUser(c)
	isAdmin := auth.IsAdmin(user)
	data := gin.H{
		"user":                user,
		"interactionEnabled":  auth.IsInteractionEnabled(),
		"isAdmin":             isAdmin,
		"pendingCommentCount": int64(0),
	}

	if isAdmin && auth.IsInteractionEnabled() {
		pendingCount, err := comment.CountPendingComments(c.Request.Context())
		if err != nil {
			logging.GetSystemLogger().Errorf("failed to count pending comments: %s", err.Error())
		} else {
			data["pendingCommentCount"] = pendingCount
		}
	}

	return data
}
