package handler

import (
	"html/template"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/narasux/goblog/pkg/common/auth"
	"github.com/narasux/goblog/pkg/logging"
	"github.com/narasux/goblog/pkg/service/comment"
	"github.com/narasux/goblog/pkg/storage"
	"github.com/narasux/goblog/pkg/utils/markdownx"
)

type pendingCommentView struct {
	ID          int64
	CreatedAt   time.Time
	ContentHTML template.HTML
	User        *comment.CommentUser
	ArticleID   string
	ArticleName string
	Parent      *pendingParentView
}

type pendingParentView struct {
	Username    string
	ContentHTML template.HTML
}

// GetPendingCommentsPage 获取待审核评论列表页（仅管理员）
func GetPendingCommentsPage(c *gin.Context) {
	if !auth.IsInteractionEnabled() || !auth.IsAdmin(auth.GetLoginUser(c)) {
		c.HTML(http.StatusNotFound, "404.html", nil)
		return
	}

	pendingComments, err := comment.GetPendingComments(c.Request.Context())
	if err != nil {
		logging.GetSystemLogger().Errorf("failed to get pending comments: %s", err.Error())
		c.String(http.StatusInternalServerError, "加载待审核评论失败，请稍后重试")
		return
	}

	views := make([]pendingCommentView, 0, len(pendingComments))
	for _, item := range pendingComments {
		user := item.User
		if user == nil {
			user = &comment.CommentUser{Username: "未知用户"}
		}

		articleName := item.ArticleID
		if article := storage.BlogData.Articles.GetByID(item.ArticleID); article != nil {
			articleName = article.Title
		}

		view := pendingCommentView{
			ID:          item.ID,
			CreatedAt:   item.CreatedAt,
			ContentHTML: template.HTML(markdownx.ToHTML([]byte(item.Content))),
			User:        user,
			ArticleID:   item.ArticleID,
			ArticleName: articleName,
		}
		if item.Parent != nil {
			parentUsername := "未知用户"
			if item.Parent.User != nil {
				parentUsername = item.Parent.User.Username
			}
			view.Parent = &pendingParentView{
				Username:    parentUsername,
				ContentHTML: template.HTML(markdownx.ToHTML([]byte(item.Parent.Content))),
			}
		}
		views = append(views, view)
	}

	data := commonPageData(c)
	data["pendingCommentCount"] = len(views)
	data["comments"] = views
	c.HTML(http.StatusOK, "admin_comments.html", data)
}
