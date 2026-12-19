# GoBlog

Personal blog source code and article data.

## 评论审核

- 设置 `INTERACTION_ENABLED=true` 开启 GitHub 登录与评论。
- 在服务端环境变量 `ADMIN_GITHUB_ID` 中填写管理员的 GitHub 数字用户 ID；可从 `https://api.github.com/users/你的GitHub用户名` 返回的 `id` 字段获取。只有该账号可以在文章页审核通过或删除评论。
- 新评论需管理员审核通过后才会公开；管理员自己的评论直接公开；普通用户编辑已通过的评论后会重新进入待审核。升级前已有的评论会自动保留为已通过。
- 管理员页面顶部会显示待审核评论数量，点击铃铛进入 `/admin/comments` 集中审核列表，无需逐篇文章查找。

管理员身份只根据服务端配置的 GitHub 数字 ID 和 GitHub OAuth 登录后保存的 GitHub 数字用户 ID 判断，不接收前端传入的判断结果。GitHub 用户名可以被修改，旧用户名之后也可能被他人重新注册，因此不用于管理员身份判断。
