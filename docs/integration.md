# Points Pay 接入文档

## 概述

Points Pay 为平台内业务系统提供积分支付能力。业务方通过 API 创建积分支付订单，获取收银台 URL 引导用户确认支付，通过异步通知接收支付结果。

## 接入流程

```
1. 申请 app_id / app_secret
        ↓
2. 配置 notify_url / return_url 白名单
        ↓
3. 业务方创建积分支付订单 → 获得 checkout_url
        ↓
4. 引导用户打开 checkout_url → 用户确认支付
        ↓
5. 接收异步通知 → 更新业务订单状态
        ↓
6. (可选) 主动查询支付结果 / 退款
```

---

## 第一步：申请应用凭证

联系平台管理员申请应用，提供以下信息：

| 信息 | 说明 | 示例 |
|------|------|------|
| 应用名称 | 业务系统名称 | "会员中心" |
| notify_url | 接收支付通知的 URL | `https://member.example.com/api/pay-callback` |
| notify_secret | 通知签名密钥（自行生成 32 位随机字符串） | `a1b2...f8` |
| return_url 白名单 | 允许跳转的域名列表 | `["member.example.com"]` |
| IP 白名单 | 允许调用 API 的服务器 IP | `["10.0.1.0/24"]` |

管理员会返回：
- `app_id`：应用标识，如 `app_a1b2c3d4`
- `app_secret`：API 签名密钥（32 位随机字符串）

**请妥善保管 app_secret 和 notify_secret，切勿泄露或提交到代码仓库。**

---

## 第二步：API 签名算法

所有业务方 API 请求需要在 HTTP 头中携带签名信息。

### 签名头

```
X-App-Id: app_a1b2c3d4
X-Timestamp: 1714309200
X-Nonce: a1b2c3d4e5f6a7b8
X-Signature: dGhpcyBpcyBhbiBleGFtcGxl...
```

### 签名计算

```
payload = HTTP方法 + 请求路径 + Timestamp + Nonce + 请求体
signature = Base64( HMAC-SHA256( app_secret, payload ) )
```

### 代码示例

**Go：**

```go
import (
    "crypto/hmac"
    "crypto/sha256"
    "encoding/base64"
    "fmt"
    "time"
)

func generateSignature(appSecret, method, path, body string) (string, string, string) {
    timestamp := fmt.Sprintf("%d", time.Now().Unix())
    nonce := generateRandomHex(16) // 32个十六进制字符

    payload := fmt.Sprintf("%s%s%s%s%s", method, path, timestamp, nonce, body)
    mac := hmac.New(sha256.New, []byte(appSecret))
    mac.Write([]byte(payload))
    signature := base64.StdEncoding.EncodeToString(mac.Sum(nil))

    return timestamp, nonce, signature
}
```

**Java：**

```java
import javax.crypto.Mac;
import javax.crypto.spec.SecretKeySpec;
import java.util.Base64;
import java.security.SecureRandom;

public String[] generateSignature(String appSecret, String method, String path, String body) {
    String timestamp = String.valueOf(System.currentTimeMillis() / 1000);
    String nonce = generateRandomHex(16);

    String payload = method + path + timestamp + nonce + body;
    Mac mac = Mac.getInstance("HmacSHA256");
    mac.init(new SecretKeySpec(appSecret.getBytes(), "HmacSHA256"));
    String signature = Base64.getEncoder().encodeToString(mac.doFinal(payload.getBytes()));

    return new String[]{timestamp, nonce, signature};
}
```

**Python：**

```python
import hmac, hashlib, base64, time, secrets

def generate_signature(app_secret: str, method: str, path: str, body: str):
    timestamp = str(int(time.time()))
    nonce = secrets.token_hex(16)

    payload = f"{method}{path}{timestamp}{nonce}{body}"
    sig = hmac.new(app_secret.encode(), payload.encode(), hashlib.sha256).digest()
    signature = base64.b64encode(sig).decode()

    return timestamp, nonce, signature
```

**JavaScript/Node.js：**

```javascript
const crypto = require('crypto');

function generateSignature(appSecret, method, path, body) {
    const timestamp = Math.floor(Date.now() / 1000).toString();
    const nonce = crypto.randomBytes(16).toString('hex');

    const payload = method + path + timestamp + nonce + body;
    const signature = crypto
        .createHmac('sha256', appSecret)
        .update(payload)
        .digest('base64');

    return { timestamp, nonce, signature };
}
```

### 签名校验规则

服务端按以下规则校验每个请求：

1. `|当前时间 - X-Timestamp| < 300 秒`，防止时间窗口外的重放攻击
2. `X-Nonce` 在 10 分钟内不能重复使用（Redis 去重）
3. 用 `app_id` 查出的 `app_secret` 重新计算签名，与 `X-Signature` 常量时间比较

> 如果签名校验失败，返回 HTTP 401，错误码 1001。

---

## 第三步：创建支付订单

```bash
curl -X POST https://pay.example.com/api/v1/orders \
  -H "Content-Type: application/json" \
  -H "X-App-Id: app_a1b2c3d4" \
  -H "X-Timestamp: 1714309200" \
  -H "X-Nonce: a1b2c3d4e5f6a7b8" \
  -H "X-Signature: dGhpcyBpcyBhbiBleGFtcGxl..." \
  -d '{
    "app_id": "app_a1b2c3d4",
    "merchant_order_no": "M20260428001",
    "user_id": "user_12345",
    "points_type": "gold",
    "amount": 1000,
    "subject": "Premium Membership (1 month)",
    "mode": "direct",
    "idempotency_key": "ik_abc123def456"
  }'
```

### 幂等性

- 每次创建订单请求必须携带唯一的 `idempotency_key`
- 相同 `idempotency_key` 的重复请求返回首次请求的结果（无论成功或失败）
- 幂等键有效期为 24 小时，过期后相同 key 会创建新订单
- 建议使用 `ik_{业务前缀}_{唯一标识}` 格式

### merchant_order_no 唯一性

- 同一 `app_id` 下的 `merchant_order_no` 必须唯一
- 如果重复，返回错误码 1003

### 支付模式选择

| 模式 | 说明 | 适用场景 |
|------|------|---------|
| `direct` | 用户确认后立即扣减积分 | 虚拟商品、会员、一次性购买 |
| `auth_capture` | 先冻结积分，商户确认后扣减 | 预订、押金、服务后扣费 |

---

## 第四步：处理收银台 URL

创建订单成功后，获取 `checkout_url`：

```
https://pay.example.com/checkout?token=eyJhbGciOiJIUzI1NiJ9...
```

**将 checkout_url 返回给前端，引导用户跳转。**

- 如果是 Web 业务：直接 `window.location.href = checkout_url`
- 如果是移动端：在 WebView 或系统浏览器中打开
- Token 有效期为 15 分钟，超时后需重新创建订单获取新 URL

用户支付成功后：
- 收银台页面展示支付成功信息
- 如果创建订单时传了 `return_url`，3 秒后自动跳转（携带 `?order_no=xxx&status=paid`）

---

## 第五步：处理异步通知

### 通知格式

系统向业务方的 `notify_url` 发送 POST 请求：

```
POST {notify_url}
Content-Type: application/json
X-Notify-Id: notif_20260428100500000001
X-Notify-Signature: t=1714309500,sig=base64signature...
```

**请求体：**

```json
{
  "notify_id": "notif_20260428100500000001",
  "notify_type": "payment.succeeded",
  "order_no": "PP20260428000001",
  "merchant_order_no": "M20260428001",
  "user_id": "user_12345",
  "points_type": "gold",
  "amount": 1000,
  "status": "paid",
  "mode": "direct",
  "paid_at": "2026-04-28T10:05:00Z",
  "metadata": { "plan": "premium" }
}
```

### 通知事件类型

| notify_type | 说明 | status 值 |
|-------------|------|-----------|
| `payment.succeeded` | 支付成功 | `paid` |
| `payment.cancelled` | 订单取消 | `cancelled` |
| `payment.expired` | 订单过期 | `expired` |
| `refund.succeeded` | 退款成功 | — |
| `refund.failed` | 退款失败 | — |

### 验签方法

```
1. 从 X-Notify-Signature 解析 t={timestamp} 和 sig={signature}
2. 检查 |当前时间 - t| < 300 秒
3. payload = t + "." + 原始请求体
4. expected = HMAC-SHA256(notify_secret, payload) → base64
5. 常量时间比较 sig == expected
```

**Go 验签示例：**

```go
func verifyNotifySignature(notifySecret, header, body string) bool {
    var ts int64
    var sig string
    fmt.Sscanf(header, "t=%d,sig=%s", &ts, &sig)

    if abs(time.Now().Unix()-ts) > 300 {
        return false
    }

    payload := fmt.Sprintf("%d.%s", ts, body)
    mac := hmac.New(sha256.New, []byte(notifySecret))
    mac.Write([]byte(payload))
    expected := base64.StdEncoding.EncodeToString(mac.Sum(nil))

    return hmac.Equal([]byte(sig), []byte(expected))
}
```

### 业务方应返回

```json
{"code": 0, "message": "success"}
```

HTTP 200 即视为通知成功。任何非 200 响应会触发重试。

### 幂等处理建议

- 使用 `notify_id` 作为幂等键，防止重复处理同一通知
- 收到通知后，建议通过查询 API（`GET /orders/:order_no`）确认订单状态
- 业务方可能收到重复通知，请确保处理逻辑幂等

### 重试策略

通知失败时的重试间隔：

```
1 分钟 → 5 分钟 → 15 分钟 → 30 分钟 → 1 小时
→ 2 小时 → 4 小时 → 8 小时 → 8 小时...（最多 15 次 / 72 小时）
```

超过最大重试次数后，通知状态标记为 `failed`。管理员可在后台手动重发。

---

## 第六步：主动查询（可选）

如果不依赖异步通知，业务方也可以主动查询支付结果：

```bash
# 按系统订单号查询
curl https://pay.example.com/api/v1/orders/PP20260428000001 \
  -H "X-App-Id: app_a1b2c3d4" \
  -H "X-Timestamp: ..." \
  -H "X-Nonce: ..." \
  -H "X-Signature: ..."

# 按商户订单号查询
curl https://pay.example.com/api/v1/orders/merchant/M20260428001 \
  -H "X-App-Id: app_a1b2c3d4" \
  -H "X-Timestamp: ..." \
  -H "X-Nonce: ..." \
  -H "X-Signature: ..."
```

---

## 完整流程图

```
业务方服务器                        Points Pay                      用户浏览器
     |                                  |                               |
     |-- POST /orders ---------------->|                               |
     |   (HMAC 签名 + 幂等键)           |                               |
     |                                  |-- 创建订单 (status=pending)   |
     |                                  |-- 生成 checkout_token (JWT)  |
     |<-- checkout_url ----------------|                               |
     |                                  |                               |
     |   (返回 checkout_url 给前端)       |                               |
     |------------------------------------------------------------------>|
     |                                  |                               |
     |                                  |   用户打开 checkout_url       |
     |                                  |<-- GET /checkout/page --------|
     |                                  |-- 校验 JWT + Nonce            |
     |                                  |-- 返回订单 + 余额 + CSRF ----|
     |                                  |                               |
     |                                  |   用户点击"确认支付"           |
     |                                  |<-- POST /checkout/confirm ----|
     |                                  |                               |
     |                                  |-- BEGIN TXN                   |
     |                                  |-- SELECT FOR UPDATE account   |
     |                                  |-- 检查余额                    |
     |                                  |-- 扣减积分                    |
     |                                  |-- INSERT ledger (debit)       |
     |                                  |-- UPDATE order → paid         |
     |                                  |-- COMMIT                      |
     |                                  |                               |
     |                                  |-- Enqueue notify (Redis)      |
     |                                  |-- 返回成功 + 余额 ---------->|
     |                                  |                               |
     |                                  |   (Async Worker)              |
     |                                  |-- 签名 + POST notify -------->|
     |<-- 200 {"code":0} --------------|                               |
     |                                  |                               |
     |   (更新业务订单状态)               |                               |
```

---

## 常见问题

### Q: 用户积分不足如何处理？

收银台页面会显示"积分不足"状态，确认按钮不可点击。业务方也可以在创建订单前通过 Balance API 预检查用户余额。

### Q: checkout_url 过期了怎么办？

Token 有效期为 15 分钟。过期后需重新调用创建订单接口（使用新的 `idempotency_key`）获取新的 checkout_url。

### Q: 用户重复打开同一个 checkout_url 多次支付？

不能。每个 checkout_token 内含有随机 nonce，确认支付后 nonce 被 Redis 标记为已使用，后续请求会被拒绝。

### Q: 通知收不到怎么办？

1. 检查业务方 notify_url 是否可从 Points Pay 服务器访问（公网可达或内网互通）
2. 检查 notify_secret 是否一致
3. 联系管理员在后台查看通知记录和状态
4. 可请求管理员手动重发通知

### Q: 如何接入 auth_capture 模式？

创建订单时传入 `"mode": "auth_capture"`。用户确认后积分被冻结（状态变为 `authorized`），业务方在服务交付后调用 `/orders/:order_no/capture` 正式扣减，或调用 `/orders/:order_no/cancel` 取消并解冻。

### Q: 退款后积分有效期怎么处理？

当前版本退款积分不恢复原有效期（积分不过期或统一管理）。后续版本将通过 `points_balance_detail` 表支持精细化有效期管理。
