# Points Pay API 文档

## 通用约定

### 基础 URL

- 生产环境：`https://pay.example.com/api/v1`
- 开发环境：`http://localhost:8080/api/v1`

### 响应格式

```json
{
  "code": 0,
  "message": "success",
  "data": { ... }
}
```

### 错误码

| 错误码 | 说明 |
|--------|------|
| 0 | 成功 |
| 1001 | 签名无效 |
| 1002 | 应用已禁用 |
| 1003 | 重复订单 (merchant_order_no 已存在) |
| 1004 | 幂等键无效 |
| 2001 | 订单不存在 |
| 2002 | 订单不可取消 |
| 2003 | 订单不可退款 |
| 3001 | 积分余额不足 |
| 3002 | 账户不存在 |
| 4001 | Token 已过期 |
| 4002 | Token 无效 |
| 4003 | CSRF Token 不匹配 |
| 4004 | 请求频率过高 |
| 5001 | 退款金额超出 |
| 9999 | 内部错误 |

---

## 一、业务方 API（需要签名验证）

所有业务方 API 需要携带以下 HTTP 头：

```
X-App-Id: app_a1b2c3d4
X-Timestamp: 1714309200
X-Nonce: a1b2c3d4e5f6a7b8 (32位随机hex)
X-Signature: base64(HMAC-SHA256(app_secret, method+path+timestamp+nonce+body))
```

签名算法详见 [接入文档](./integration.md#签名算法)。

---

### 1.1 创建积分支付订单

```
POST /api/v1/orders
```

**请求体：**

```json
{
  "app_id": "app_a1b2c3d4",
  "merchant_order_no": "M20260428001",
  "user_id": "user_12345",
  "points_type": "gold",
  "amount": 1000,
  "subject": "Premium Membership (1 month)",
  "body": "Subscription to premium tier for 30 days",
  "return_url": "https://merchant.example.com/order/complete",
  "mode": "direct",
  "notify_url": "https://merchant.example.com/callback/payment",
  "metadata": {
    "plan": "premium",
    "months": 1
  },
  "idempotency_key": "ik_abc123def456"
}
```

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| app_id | string | 是 | 应用 ID |
| merchant_order_no | string | 是 | 业务方订单号，同一 app 下唯一 |
| user_id | string | 是 | 用户 ID |
| points_type | string | 是 | 积分类型，如 gold |
| amount | int64 | 是 | 支付积分数量（最小单位，正整数） |
| subject | string | 是 | 订单标题 |
| body | string | 否 | 订单描述 |
| return_url | string | 否 | 支付完成后跳转地址 |
| mode | string | 否 | 支付模式：`direct`(默认) / `auth_capture` |
| notify_url | string | 否 | 通知地址（覆盖应用默认配置） |
| metadata | object | 否 | 业务自定义数据 |
| idempotency_key | string | 是 | 幂等键，用于防止重复创建 |

**响应 (201)：**

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "order_no": "PP20260428000001",
    "merchant_order_no": "M20260428001",
    "status": "pending",
    "amount": 1000,
    "points_type": "gold",
    "mode": "direct",
    "subject": "Premium Membership (1 month)",
    "checkout_url": "https://pay.example.com/checkout?token=eyJhbGciOiJIUzI1NiJ9...",
    "expired_at": "2026-04-28T10:15:00Z",
    "created_at": "2026-04-28T10:00:00Z"
  }
}
```

> `checkout_url` 是用户点击后跳转到积分收银台的完整 URL。业务方应将该 URL 返回给前端，引导用户打开。

---

### 1.2 查询订单

```
GET /api/v1/orders/:order_no
```

**响应：**

```json
{
  "code": 0,
  "data": {
    "order_no": "PP20260428000001",
    "merchant_order_no": "M20260428001",
    "status": "paid",
    "amount": 1000,
    "points_type": "gold",
    "mode": "direct",
    "subject": "Premium Membership (1 month)",
    "body": "Subscription to premium tier for 30 days",
    "metadata": { "plan": "premium" },
    "paid_at": "2026-04-28T10:05:00Z",
    "expired_at": "2026-04-28T10:15:00Z",
    "created_at": "2026-04-28T10:00:00Z"
  }
}
```

---

### 1.3 按商户订单号查询

```
GET /api/v1/orders/merchant/:merchant_order_no
```

返回格式同上。

---

### 1.4 取消订单

```
POST /api/v1/orders/:order_no/cancel
```

**请求体：**

```json
{
  "app_id": "app_a1b2c3d4",
  "reason": "Customer requested cancellation"
}
```

**响应：**

```json
{
  "code": 0,
  "data": {
    "order_no": "PP20260428000001",
    "status": "cancelled",
    "cancelled_at": "2026-04-28T10:08:00Z"
  }
}
```

> - 仅 `pending` 和 `authorized` 状态的订单可取消
> - `authorized` 状态取消时会解冻积分
> - 取消后发送 `payment.cancelled` 通知

---

### 1.5 捕获订单（仅 auth_capture 模式）

```
POST /api/v1/orders/:order_no/capture
```

**请求体：**

```json
{
  "app_id": "app_a1b2c3d4",
  "idempotency_key": "ik_capture_123"
}
```

**响应：**

```json
{
  "code": 0,
  "data": {
    "order_no": "PP20260428000001",
    "status": "paid",
    "paid_at": "2026-04-28T10:05:00Z"
  }
}
```

> 仅 `authorized` 状态的订单可捕获。捕获成功后发送 `payment.succeeded` 通知。

---

### 1.6 创建退款

```
POST /api/v1/refunds
```

**请求体：**

```json
{
  "app_id": "app_a1b2c3d4",
  "order_no": "PP20260428000001",
  "refund_amount": 500,
  "reason": "Partial refund for partial service",
  "idempotency_key": "ik_refund_123"
}
```

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| app_id | string | 是 | 应用 ID |
| order_no | string | 是 | 支付订单号 |
| refund_amount | int64 | 是 | 退款金额，必须 > 0 |
| reason | string | 否 | 退款原因 |
| idempotency_key | string | 是 | 幂等键 |

**响应：**

```json
{
  "code": 0,
  "data": {
    "refund_no": "RF20260428000001",
    "order_no": "PP20260428000001",
    "original_amount": 1000,
    "refund_amount": 500,
    "reason": "Partial refund",
    "status": "success",
    "created_at": "2026-04-28T11:00:00Z"
  }
}
```

**退款规则：**

- 仅 `paid` 或 `partial_refunded` 状态的订单可退款
- 累计退款金额不能超过订单总额
- 多次退款直到金额等于订单总额时，订单状态变为 `refunded`
- 退款成功后发送 `refund.succeeded` 通知

---

### 1.7 查询退款

```
GET /api/v1/refunds/:refund_no
```

**响应：**

```json
{
  "code": 0,
  "data": {
    "refund_no": "RF20260428000001",
    "order_no": "PP20260428000001",
    "original_amount": 1000,
    "refund_amount": 500,
    "reason": "Partial refund",
    "status": "success",
    "created_at": "2026-04-28T11:00:00Z"
  }
}
```

---

### 1.8 查询积分余额

```
GET /api/v1/accounts/:user_id/balance?points_type=gold
```

**响应：**

```json
{
  "code": 0,
  "data": {
    "user_id": "user_12345",
    "points_type": "gold",
    "balance": 4000,
    "frozen_balance": 0
  }
}
```

---

### 1.9 查询积分流水

```
GET /api/v1/accounts/:user_id/ledger?points_type=gold&page=1&size=20
```

**响应：**

```json
{
  "code": 0,
  "data": {
    "total": 150,
    "page": 1,
    "size": 20,
    "records": [
      {
        "id": 1001,
        "amount": -1000,
        "type": "debit",
        "balance_before": 5000,
        "balance_after": 4000,
        "description": "Payment for order PP20260428000001",
        "created_at": "2026-04-28T10:05:00Z"
      }
    ]
  }
}
```

流水类型：`debit`(扣减) / `credit`(退款/发放) / `freeze`(冻结) / `unfreeze`(解冻) / `capture`(捕获) / `admin_adjust`(人工调账)

---

## 二、收银台 API（用户端，无需签名）

### 2.1 获取收银台信息

```
GET /api/v1/checkout/page?token={checkout_token}
```

**响应：**

```json
{
  "code": 0,
  "data": {
    "order_no": "PP20260428000001",
    "subject": "Premium Membership (1 month)",
    "body": "Subscription to premium tier for 30 days",
    "amount": 1000,
    "points_type": "gold",
    "points_balance": 5000,
    "csrf_token": "csrf_a1b2c3d4e5f6a7b8",
    "expired_at": "2026-04-28T10:15:00Z"
  }
}
```

> `points_balance` 由服务端根据 token 中的 user_id 查询，前端无法伪造。

---

### 2.2 确认支付

```
POST /api/v1/checkout/confirm
```

**请求体：**

```json
{
  "token": "eyJhbGciOiJIUzI1NiJ9...",
  "csrf_token": "csrf_a1b2c3d4e5f6a7b8"
}
```

**响应：**

```json
{
  "code": 0,
  "data": {
    "order_no": "PP20260428000001",
    "status": "paid",
    "amount": 1000,
    "balance_after": 4000,
    "paid_at": "2026-04-28T10:05:00Z"
  }
}
```

**错误响应：**

| 错误信息 | 说明 |
|----------|------|
| `token_invalid` | Token 过期或无效 |
| `token_already_used` | Token 已使用（防重放） |
| `csrf_invalid` | CSRF Token 无效 |
| `insufficient_balance` | 积分余额不足 |
| `order_not_payable` | 订单已支付/已取消/已过期 |

---

## 三、管理端 API

### 3.1 管理员登录

```
POST /api/v1/admin/login
```

**请求体：**

```json
{
  "username": "admin",
  "password": "your-password"
}
```

**响应：**

```json
{
  "code": 0,
  "data": {
    "token": "eyJhbGciOiJIUzI1NiJ9...",
    "expires_in": 1800
  }
}
```

> Token 有效期 30 分钟。后续请求携带 `Authorization: Bearer {token}`。

---

### 3.2 搜索订单

```
GET /api/v1/admin/orders?app_id=xxx&user_id=xxx&status=paid&page=1&size=20
Authorization: Bearer {token}
```

需要角色：`operator` / `super_admin`

---

### 3.3 手动调账

```
POST /api/v1/admin/adjust
Authorization: Bearer {token}
```

**请求体：**

```json
{
  "user_id": "user_12345",
  "points_type": "gold",
  "amount": 500,
  "reason": "补偿发放 - 活动奖励漏发"
}
```

> `amount` 正数为增加积分，负数为扣减积分。需要 `super_admin` 角色。操作自动记录审计日志。

---

### 3.4 管理端首页统计

```
GET /api/v1/admin/dashboard
Authorization: Bearer {token}
```

**响应：**

```json
{
  "code": 0,
  "data": {
    "today_orders": 156,
    "today_revenue": 50000,
    "pending_orders": 12,
    "total_accounts": 3420,
    "recent_orders": [
      {
        "order_no": "PP20260428000001",
        "merchant_order_no": "M20260428001",
        "status": "paid",
        "amount": 1000,
        "points_type": "gold",
        "mode": "direct",
        "subject": "Premium Membership",
        "created_at": "2026-04-28T10:00:00Z"
      }
    ]
  }
}
```

> 所有已登录的管理员均可访问。

---

### 3.5 查询用户积分账户

```
GET /api/v1/admin/accounts/:user_id
Authorization: Bearer {token}
```

需要角色：`operator` / `super_admin`

**响应：**

```json
{
  "code": 0,
  "data": [
    {
      "user_id": "user_12345",
      "points_type": "gold",
      "balance": 4000,
      "frozen_balance": 500
    },
    {
      "user_id": "user_12345",
      "points_type": "silver",
      "balance": 2000,
      "frozen_balance": 0
    }
  ]
}
```

> 返回该用户在所有积分类型下的账户余额和冻结余额。

---

### 3.6 查询审计日志

```
GET /api/v1/admin/audit?target_type=account&target_id=1&page=1&size=20
Authorization: Bearer {token}
```

需要角色：`operator` / `super_admin`

---

## 四、异步通知

系统在以下事件发生时向业务方 `notify_url` 发送 POST 通知：

| 事件类型 | 触发时机 |
|----------|----------|
| `payment.succeeded` | 支付成功 |
| `payment.cancelled` | 订单取消 |
| `payment.expired` | 订单过期 |
| `refund.succeeded` | 退款成功 |
| `refund.failed` | 退款失败 |

通知格式和验签详见 [接入文档 - 异步通知](./integration.md#异步通知)。
