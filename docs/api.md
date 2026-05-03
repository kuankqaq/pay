# Points Pay API 文档

本文档描述 Points Pay 的全部对接接口，包含商户侧接口、收银台接口、管理端接口、用户中心接口，以及三方跳转支付的生产约束。

## 1. 通用约定

### 1.1 Base URL

- 生产环境：`https://pay.kuank.top/api/v1`
- 开发环境：`http://localhost:8080/api/v1`

### 1.2 响应格式

所有接口统一返回：

```json
{
  "code": 0,
  "message": "success",
  "data": {}
}
```

`code = 0` 表示成功，非 0 表示失败。

### 1.3 常用错误码

| 错误码 | 说明 |
|---|---|
| 0 | 成功 |
| 1001 | 签名无效 |
| 1002 | 应用已禁用 |
| 1003 | 重复订单（merchant_order_no 已存在） |
| 1004 | 幂等键无效 |
| 2001 | 订单不存在 |
| 2002 | 订单不可取消 |
| 2003 | 订单不可退款 |
| 3001 | 积分余额不足 |
| 3002 | 账户不存在 |
| 4001 | Token 过期 |
| 4002 | Token 无效 |
| 4003 | CSRF 校验失败 |
| 4004 | 请求频率过高 |
| 4005 | `return_url` 不在白名单 |
| 5001 | 退款金额超限 |
| 9999 | 内部错误 |

---

## 2. 商户 API（需签名）

> 说明：本组接口要求业务方服务端发起请求并完成签名。

### 2.1 创建支付订单

`POST /api/v1/orders`

#### 请求字段

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| app_id | string | 是 | 商户应用 ID |
| merchant_order_no | string | 是 | 业务侧订单号（同 app 下唯一） |
| user_id | string | 是 | 用户标识 |
| points_type | string | 是 | 积分类型，仅允许 `points` / `credits` |
| amount | int64 | 是 | 支付积分数量（正整数） |
| subject | string | 是 | 订单标题 |
| body | string | 否 | 订单描述 |
| return_url | string | 否 | 支付成功后的回跳地址（需命中白名单） |
| mode | string | 否 | `direct` / `auth_capture`，默认 `direct` |
| notify_url | string | 否 | 回调地址，不传则使用应用默认配置 |
| metadata | object | 否 | 扩展字段 |
| idempotency_key | string | 是 | 幂等键 |

#### 请求示例

```json
{
  "app_id": "app_demo_001",
  "merchant_order_no": "M202604300001",
  "user_id": "user_1001",
  "points_type": "points",
  "amount": 500,
  "subject": "会员续费",
  "body": "月度会员",
  "return_url": "https://merchant.example.com/pay/return",
  "mode": "direct",
  "idempotency_key": "ik_202604300001"
}
```

#### 成功响应示例

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "order_no": "PP20260430000001",
    "merchant_order_no": "M202604300001",
    "status": "pending",
    "amount": 500,
    "points_type": "points",
    "mode": "direct",
    "subject": "会员续费",
    "checkout_url": "https://pay.kuank.top/checkout?token=...",
    "expired_at": "2026-04-30T10:15:00Z",
    "created_at": "2026-04-30T10:00:00Z"
  }
}
```

### 2.2 查询订单

- `GET /api/v1/orders/:order_no`
- `GET /api/v1/orders/merchant/:merchant_order_no`

### 2.3 取消订单

`POST /api/v1/orders/:order_no/cancel`

### 2.4 捕获订单（auth_capture）

`POST /api/v1/orders/:order_no/capture`

### 2.5 退款

- `POST /api/v1/refunds`
- `GET /api/v1/refunds/:refund_no`

### 2.6 账户查询

- `GET /api/v1/accounts/:user_id/balance`
- `GET /api/v1/accounts/:user_id/ledger`

---

## 3. 收银台 API（用户端）

### 3.1 获取收银台信息

`GET /api/v1/checkout/page?token=...`

#### 返回字段

- `order_no`
- `subject`
- `body`
- `amount`
- `points_type`
- `points_balance`
- `csrf_token`
- `expired_at`
- `return_url`（若创建订单时传入）

### 3.2 确认支付

`POST /api/v1/checkout/confirm`

```json
{
  "token": "xxx",
  "csrf_token": "xxx"
}
```

#### 成功返回关键字段

- `order_no`
- `status`
- `amount`
- `balance_after`
- `paid_at`
- `return_ts`（可选）
- `return_sign`（可选）

---

## 4. 管理端 API

### 4.1 登录与鉴权

- `POST /api/v1/admin/login`
- `POST /api/v1/admin/logout`
- `GET /api/v1/admin/me`

### 4.2 管理功能

- `GET /api/v1/admin/dashboard`
- `GET /api/v1/admin/orders`
- `POST /api/v1/admin/adjust`
- `GET /api/v1/admin/audit`
- `GET /api/v1/admin/accounts/:user_id`

### 4.3 商户应用管理

> 本组接口需要管理端登录态。查询允许 `operator` / `super_admin`，创建、修改、启停、删除仅允许 `super_admin`。

#### 查询应用列表

`GET /api/v1/admin/apps`

返回 `MerchantApp[]`：

| 字段 | 类型 | 说明 |
|---|---|---|
| app_id | string | 商户应用 ID |
| app_name | string | 应用名称 |
| status | int | `1` 启用，`0` 禁用 |
| notify_url | string | 默认异步通知地址 |
| return_urls | string[] | 回跳白名单 |
| ip_whitelist | string[] | IP 白名单 |
| rate_limit_qps | int | QPS 限流 |
| created_at | string | 创建时间 |
| updated_at | string | 更新时间 |

#### 创建应用

`POST /api/v1/admin/apps`

```json
{
  "app_name": "Demo 商户",
  "notify_url": "https://merchant.example.com/pay/notify",
  "return_urls": ["https://merchant.example.com"],
  "ip_whitelist": ["203.0.113.10"],
  "rate_limit_qps": 100
}
```

可选传入 `app_id`、`app_secret`、`notify_secret`；不传时平台自动生成。创建成功会返回 `app_secret` 与 `notify_secret`，这两个密钥只在创建响应中返回，请立即保存。

#### 修改应用

`PUT /api/v1/admin/apps/:app_id`

```json
{
  "app_name": "Demo 商户",
  "notify_url": "https://merchant.example.com/pay/notify",
  "return_urls": ["https://merchant.example.com", "https://m.merchant.example.com"],
  "ip_whitelist": ["203.0.113.10"],
  "rate_limit_qps": 200
}
```

该接口修改应用名称、通知地址、回跳白名单、IP 白名单和 QPS 限流，不修改 `app_secret` / `notify_secret` / `status`。

#### 启用或禁用应用

`POST /api/v1/admin/apps/:app_id/status`

```json
{
  "status": 0
}
```

`status` 仅允许 `0` 或 `1`。禁用后，商户侧签名接口会返回“应用已禁用”。

#### 删除应用

`DELETE /api/v1/admin/apps/:app_id`

删除仅适用于没有历史订单引用的商户应用。若已有订单通过外键引用该应用，数据库会拒绝删除；此时应优先禁用应用，保留历史订单与对账链路。

---

## 5. 用户中心 API（新增）

### 5.1 用户注册

`POST /api/v1/user/register`

```json
{
  "username": "alice",
  "password": "alice-pass-123"
}
```

### 5.2 用户登录

`POST /api/v1/user/login`

登录成功后服务端设置 `user_session` Cookie。

### 5.3 用户信息

- `GET /api/v1/user/me`
- `POST /api/v1/user/logout`

### 5.4 用户资产

- `GET /api/v1/user/accounts`

### 5.5 用户转账

`POST /api/v1/user/transfers`

```json
{
  "to_user_id": "bob",
  "points_type": "points",
  "amount": 100,
  "note": "gift"
}
```

### 5.6 转账记录

`GET /api/v1/user/transfers?page=1&size=20`

---

## 6. 三方跳转支付生产约束

### 6.1 return_url 白名单

创建订单时若传 `return_url`，其 host 必须命中商户应用配置的 `return_urls`。不匹配返回错误码 `4005`。

### 6.2 回跳参数

支付成功回跳会携带：

- `order_no`
- `status`
- `ts`
- `sign`

### 6.3 回跳签名算法

`sign = base64(hmac_sha256(notify_secret, order_no + "|" + status + "|" + ts))`

建议业务方：

1. 校验 `ts` 时间窗（防重放）
2. 校验 `sign` 后再落业务状态
3. 与异步通知联合确认最终状态

---

## 7. 异步通知

事件类型：

- `payment.succeeded`
- `payment.cancelled`
- `payment.expired`
- `refund.succeeded`
- `refund.failed`

建议对 `notify_id` 做幂等处理。

---

## 8. 排障建议

1. 报 `4005`：检查 `return_url` 与白名单域名是否匹配。
2. 收银台提示 `token_invalid`：检查 token 是否过期或被重复使用。
3. `csrf_invalid`：检查页面刷新后是否提交了旧 token。
4. 未收到通知：检查 `notify_url` 可达性、响应码与签名校验逻辑。
