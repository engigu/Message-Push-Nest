# Release Notes (v2.6.1)

## 变更内容

### 阿里云短信配置、诊断与日志增强 (#92)
- **配置指引与文案**：
  - 补充阿里云 RAM 控制台入口与 `dysms:SendSms` 最小权限自定义策略示例，增加 `RegionId` 地域参数说明；
  - 渠道配置弹窗支持选中并复制说明文字，请求异常时优先展示后端返回的错误信息。
- **测试诊断与安全脱敏**：
  - 区分阿里云业务错误与传输层错误，返回 `troubleshooting` 排查建议、阿里云诊断链接与不含密钥的 SDK 参数预览（支持解码与复制 `TemplateParam`）；
  - 对测试错误详情和日志中的 `AccessKeyId`、`AccessKeySecret`、手机号、短信正文及变量值执行脱敏；
  - 渠道单条详情接口 `GetMsgSendWay` 补齐凭据掩码处理，与列表接口保持一致；
  - 启动日志补充 `ALIYUN_SMS_TEST_FINGERPRINT_SECRET` 长度校验提示。
- **测试日志与统计隔离**：
  - 短信测试请求记录写入 `send_tasks_logs`（类型 `aliyun_sms_test`），日志列表支持展示“短信测试”徽章与搜索；
  - 统计查询（`GetStatisticData` / `GetBasicStatisticData`）排除 `aliyun_sms_test` 记录，不影响正式发送统计。

### 静态资源嵌入修复 (#93)
- 修复 Go `embed` 忽略下划线前缀前端构建产物的问题，确保所有前端静态资源完整打包进二进制文件。

### 安全依赖升级与 CI 构建优化
- 升级 `github.com/klauspost/compress` 至 `v1.20.2`、`github.com/gohugoio/hugo` 至 `v0.168.0`（Go 工具链版本同步升至 `1.27.0`）；
- 升级前端与文档站 `vite` 至 `8.4.4`、`dompurify` 至 `3.5.1`；
- 将 `deploy.yml` 与 `release.yml` 中的产物构建 runner 由 `macos-latest` 切换为 `ubuntu-24.04-arm`。
