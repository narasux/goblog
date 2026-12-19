# GoBlog

Personal blog source code and article data.

## 评论审核

- 设置 `INTERACTION_ENABLED=true` 开启 GitHub 登录与评论。
- 在服务端环境变量 `ADMIN_GITHUB_ID` 中填写管理员的 GitHub 数字用户 ID；可从 `https://api.github.com/users/你的GitHub用户名` 返回的 `id` 字段获取。只有该账号可以在文章页审核通过或删除评论。
- 新评论需管理员审核通过后才会公开；管理员自己的评论直接公开；普通用户编辑已通过的评论后会重新进入待审核。升级前已有的评论会自动保留为已通过。
- 管理员页面顶部会显示待审核评论数量，点击铃铛进入 `/admin/comments` 集中审核列表，无需逐篇文章查找。

管理员身份只根据服务端配置的 GitHub 数字 ID 和 GitHub OAuth 登录后保存的 GitHub 数字用户 ID 判断，不接收前端传入的判断结果。GitHub 用户名可以被修改，旧用户名之后也可能被他人重新注册，因此不用于管理员身份判断。

## GitHub 登录失败排查

- `/?error=invalid_state`：state Cookie 与回调的 `state` 对不上。统一从 `https://www.narasux.cn` 访问（裸域会 301 到 www，否则 Cookie 种在 `narasux.cn` 上，回调到 www 时读不到）；不要在多个标签页里交替发起登录。
- `/?error=token_exchange_failed`：查看服务端日志中 `Failed to exchange token` 后面的具体错误。若为 `context deadline exceeded (Client.Timeout exceeded while awaiting headers)`、`dial tcp ... i/o timeout` 等网络错误，说明容器访问 `github.com` 不通或不稳定；此时可在 `.env` 配置 `HTTPS_PROXY` 指向一台能访问 GitHub 的代理，然后重建容器。
- 诊断命令（在服务器上执行）：

  ```bash
  docker logs goblog-web --since 30m 2>&1 | grep -E 'Failed to exchange token|Failed to get GitHub user info'
  docker exec goblog-web sh -c 'nslookup github.com; wget -T 10 -S -O /dev/null https://github.com/login/oauth/authorize'
  curl -m 10 -I https://github.com/login/oauth/authorize   # 在宿主机上对比
  ```
