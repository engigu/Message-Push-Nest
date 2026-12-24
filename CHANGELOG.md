# Release Notes (v2.6.2)

## 安全修复与稳定性改进

### 全渠道 SSRF 防护加固
- **恢复并扩展 URL 安全校验**：
  - 在 `pkg/util/ssrf.go` 中新增 `ValidateSafeProxyURL`，并使 `localhost` / `.local` 拦截与 `ALLOW_INTRANET_WEBHOOK=true` 环境变量豁免保持一致；
  - 恢复 `WayDetailCustom` 校验，并为 `Gotify`、`Ntfy`、`PushMe`、`Bark`（含 `http://` 格式 `PushKey`）、`Telegram`（`api_host` / `proxy_url`）与 `QyWeiXinApp`（`api_host` / `proxy_url`）统一接入 `ValidateSafeURL` / `ValidateSafeProxyURL`。
- **底层安全 HTTP 客户端与超时统一**：
  - 新增 `pkg/message/http_client.go`，统一通过 `NewSafeHTTPClient`（校验实际连接 IP 防 DNS Rebinding、校验重定向防 302 跳转内网）、固定请求超时与 1MB 响应上限发送请求；
  - 覆盖 `CustomWebhook`、`Gotify`、`Ntfy`、`PushMe`、`Bark`、`Telegram`、`QyWeiXinApp`、`Dtalk` 与 `QyWeiXin` 全部 HTTP 推送客户端。
- **测试接口响应收敛**：
  - `Gotify`、`Ntfy`、`PushMe`、`Bark` 错误不再返回远端完整响应体；
  - `POST /api/v1/sendways/test` 仅向非模拟状态的管理员回显远端 `resText`，普通用户仅返回成功或失败状态。
- **安全测试**：
  - 恢复并扩展 `TestWayDetailCustomSSRFBlock`、`TestWayValidatorsSSRFBlockAndAllowIntranet`、渠道层 `TestChannelsBlockLoopbackSSRF` 与接口层 `TestSendWayTestEndpointBlocksSSRFForNonAdmin`。

致谢：感谢 Ugur Celik (`@ucsurf`) 负责任地披露相关 SSRF 风险。
