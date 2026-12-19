package comment

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"github.com/narasux/goblog/pkg/infras/database"
	"github.com/narasux/goblog/pkg/model"
)

var (
	// ErrCommentNotFound 评论不存在
	ErrCommentNotFound = errors.New("comment not found")
	// ErrCommentOwnerOnly 评论只能由作者编辑或删除
	ErrCommentOwnerOnly = errors.New("only comment owner can perform this action")
)

// CommentWithRelations 带关联信息的评论
type CommentWithRelations struct {
	ID        int64                 `json:"id"`
	ArticleID string                `json:"articleID"`
	Content   string                `json:"content"`
	Status    string                `json:"status"`
	CreatedAt time.Time             `json:"createdAt"`
	UpdatedAt time.Time             `json:"updatedAt"`
	User      *CommentUser          `json:"user"`
	Parent    *CommentWithRelations `json:"parent,omitempty"`
}

// CommentUser 评论用户信息
type CommentUser struct {
	ID        int64  `json:"id"`
	Username  string `json:"username"`
	AvatarURL string `json:"avatarURL"`
}

// GetCommentsByArticleID 获取文章的评论
// includePending 为 true 时包含待审核评论（仅管理员可见）
func GetCommentsByArticleID(ctx context.Context, articleID string, includePending bool) ([]CommentWithRelations, error) {
	db := database.Client(ctx)

	var comments []model.Comment
	query := db.Where("article_id = ?", articleID)
	if !includePending {
		query = query.Where("status = ?", model.CommentStatusApproved)
	}
	if err := query.Order("created_at DESC").Find(&comments).Error; err != nil {
		return nil, err
	}

	return buildCommentsWithRelations(db, comments, includePending)
}

// GetPendingComments 获取所有待审核评论（仅管理员使用）
func GetPendingComments(ctx context.Context) ([]CommentWithRelations, error) {
	db := database.Client(ctx)

	var comments []model.Comment
	if err := db.Where("status = ?", model.CommentStatusPending).
		Order("created_at DESC").
		Find(&comments).Error; err != nil {
		return nil, err
	}

	// 待审核列表里回复的父评论可能已经通过审核，需要一并查出作为引用上下文
	return buildCommentsWithRelations(db, comments, true)
}

// CountPendingComments 统计待审核评论数量
func CountPendingComments(ctx context.Context) (int64, error) {
	db := database.Client(ctx)

	var count int64
	if err := db.Model(&model.Comment{}).
		Where("status = ?", model.CommentStatusPending).
		Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

// buildCommentsWithRelations 为评论补充用户和父评论信息
// includeParentOutsideList 为 true 时，会查询不在当前评论列表中的父评论
func buildCommentsWithRelations(
	db *gorm.DB, comments []model.Comment, includeParentOutsideList bool,
) ([]CommentWithRelations, error) {
	// 构建评论 ID 到评论的映射
	commentMap := make(map[int64]model.Comment, len(comments))
	for _, c := range comments {
		commentMap[c.ID] = c
	}

	if includeParentOutsideList {
		missingParentIDs := make([]int64, 0)
		for _, c := range comments {
			if c.ParentID == nil {
				continue
			}
			if _, ok := commentMap[*c.ParentID]; !ok {
				missingParentIDs = append(missingParentIDs, *c.ParentID)
			}
		}
		if len(missingParentIDs) > 0 {
			var parents []model.Comment
			if err := db.Where("id IN ?", missingParentIDs).Find(&parents).Error; err != nil {
				return nil, err
			}
			for _, p := range parents {
				commentMap[p.ID] = p
			}
		}
	}

	// 获取用户信息
	userIDs := make([]int64, 0, len(commentMap))
	for _, c := range commentMap {
		userIDs = append(userIDs, c.UserID)
	}

	var users []model.User
	if len(userIDs) > 0 {
		if err := db.Where("id IN ?", userIDs).Find(&users).Error; err != nil {
			return nil, err
		}
	}

	userMap := make(map[int64]model.User)
	for _, u := range users {
		userMap[u.ID] = u
	}

	// 构建结果
	results := make([]CommentWithRelations, 0, len(comments))
	for _, c := range comments {
		commentRel := CommentWithRelations{
			ID:        c.ID,
			ArticleID: c.ArticleID,
			Content:   c.Content,
			Status:    c.Status,
			CreatedAt: c.CreatedAt,
			UpdatedAt: c.UpdatedAt,
		}

		// 添加用户信息
		if user, ok := userMap[c.UserID]; ok {
			commentRel.User = &CommentUser{
				ID:        user.ID,
				Username:  user.Username,
				AvatarURL: user.AvatarURL,
			}
		}

		// 添加父评论信息
		if c.ParentID != nil {
			if parent, ok := commentMap[*c.ParentID]; ok {
				commentRel.Parent = &CommentWithRelations{
					ID:        parent.ID,
					ArticleID: parent.ArticleID,
					Content:   parent.Content,
					Status:    parent.Status,
					CreatedAt: parent.CreatedAt,
					UpdatedAt: parent.UpdatedAt,
				}
				if parentUser, ok := userMap[parent.UserID]; ok {
					commentRel.Parent.User = &CommentUser{
						ID:        parentUser.ID,
						Username:  parentUser.Username,
						AvatarURL: parentUser.AvatarURL,
					}
				}
			}
		}

		results = append(results, commentRel)
	}

	return results, nil
}

// CreateComment 创建新评论
func CreateComment(
	ctx context.Context, articleID string, userID int64, content string, parentID *int64, status string,
) (*model.Comment, error) {
	db := database.Client(ctx)

	if status == "" {
		status = model.CommentStatusPending
	}

	comment := &model.Comment{
		ArticleID: articleID,
		UserID:    userID,
		ParentID:  parentID,
		Content:   content,
		Status:    status,
		BaseModel: model.BaseModel{
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
	}

	if err := db.Create(comment).Error; err != nil {
		return nil, err
	}

	return comment, nil
}

// UpdateComment 更新评论
// 评论被编辑后需要重新审核，status 由调用方根据是否为管理员设置为 pending 或 approved
func UpdateComment(ctx context.Context, commentID int64, userID int64, content string, status string) error {
	db := database.Client(ctx)

	if status == "" {
		status = model.CommentStatusPending
	}

	// 查询评论并验证所有权
	comment, err := getAndValidateCommentOwnership(db, commentID, userID)
	if err != nil {
		return err
	}

	// 更新评论
	updates := map[string]any{
		"content":    content,
		"status":     status,
		"updated_at": time.Now(),
	}

	return db.Model(comment).Updates(updates).Error
}

// DeleteComment 删除评论
// 评论作者或管理员可以删除评论
func DeleteComment(ctx context.Context, commentID int64, userID int64, isAdmin bool) error {
	db := database.Client(ctx)

	// 查询评论并验证权限
	comment, err := getCommentByID(db, commentID)
	if err != nil {
		return err
	}
	if !isAdmin && comment.UserID != userID {
		return ErrCommentOwnerOnly
	}

	// 软删除评论
	return db.Delete(comment).Error
}

// ApproveComment 审核通过评论
func ApproveComment(ctx context.Context, commentID int64) error {
	db := database.Client(ctx)

	comment, err := getCommentByID(db, commentID)
	if err != nil {
		return err
	}

	return db.Model(comment).Updates(map[string]any{
		"status":     model.CommentStatusApproved,
		"updated_at": time.Now(),
	}).Error
}

// getAndValidateCommentOwnership 查询评论并验证所有权
func getAndValidateCommentOwnership(db *gorm.DB, commentID int64, userID int64) (*model.Comment, error) {
	comment, err := getCommentByID(db, commentID)
	if err != nil {
		return nil, err
	}

	// 验证所有权
	if comment.UserID != userID {
		return nil, ErrCommentOwnerOnly
	}

	return comment, nil
}

// getCommentByID 根据 ID 查询评论
func getCommentByID(db *gorm.DB, commentID int64) (*model.Comment, error) {
	var comment model.Comment
	if err := db.Where("id = ?", commentID).First(&comment).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrCommentNotFound
		}
		return nil, err
	}

	return &comment, nil
}
