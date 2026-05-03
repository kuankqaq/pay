# Points Pay 接入文档

本文档面向商户研发与联调人员，描述从申请应用到生产上线的完整接入流程。

## 1. 接入总览

Points Pay 的标准链路如下：

1. 商户服务端签名调用创建订单接口
2. 平台返回 `checkout_url`
3. 商户前端跳转收银台
4. 用户确认支付
5. 平台异步通知业务系统支付结果
6. 如配置 `return_url`，收银台在成功后自动回跳

> 注意：`checkout_url` 只能由商户服务端返回给前端，前端不要自行构造。

---

## 2. 申请应用与配置

向平台管理员提供：

- 应用名称
- `notify_url`
- `notify_secret`
- `return_urls`（白名单域名）
- （可选）IP 白名单

管理员回传：

- `app_id`
- `app_secret`

### 2.1 商户字段如何获取（必须）

商户侧需要的这些字段，都不是前端生成，而是由平台侧分配/配置：

1. `app_id`：平台为商户应用分配的唯一标识  
2. `app_secret`：平台下发的 API 签名密钥（仅商户服务端保存）  
3. `notify_secret`：商户提供给平台，或由平台协助生成，用于通知验签  
4. `return_urls`：商户在平台后台登记的回跳白名单域名列表  
5. `notify_url`：商户在平台后台登记的异步通知地址

典型申请路径（建议在你们内部固定）：

- 路径 A：运营/商务提单 -> 平台管理员创建应用 -> 安全渠道下发密钥  
- 路径 B：管理后台“商户应用管理”页面申请 -> 审批通过后自动生成 `app_id/app_secret`

### 2.2 下发与保存规范

- `app_secret`、`notify_secret` 只允许保存在商户服务端配置中心/密钥系统  
- 禁止写入前端代码、公开仓库或浏览器可见配置  
- 建议支持密钥轮换（新旧密钥并行一段时间）

### 2.3 平台管理操作

平台管理员可在管理后台“商户应用”页面维护应用配置：

- 创建应用：生成或录入 `app_id/app_secret/notify_secret`，配置 `notify_url`、`return_urls`、IP 白名单与 QPS 限流
- 修改应用：更新应用名称、通知地址、回跳白名单、IP 白名单与 QPS 限流
- 启用/禁用应用：禁用后商户侧接口不可继续下单，适合暂停接入或风险处置
- 删除应用：仅适用于没有历史订单引用的应用；已有订单的应用应禁用而不是删除，以保留订单、通知、对账链路

### 2.4 联调前检查清单（商户侧）

1. 已拿到 `app_id` / `app_secret`  
2. `notify_url` 已可公网访问并返回 200  
3. `return_urls` 已配置且包含实际回跳域名  
4. 本地/测试环境签名算法已验证通过  
5. 幂等键生成策略已就绪（避免重复下单）

---

## 3. 请求签名规范

### 3.1 请求头

- `X-App-Id`
- `X-Timestamp`
- `X-Nonce`
- `X-Signature`

### 3.2 签名串

`METHOD + PATH + TIMESTAMP + NONCE + BODY`

### 3.3 签名算法

`base64(hmac_sha256(app_secret, payload))`

### 3.4 服务端校验要点

- 时间窗校验（防重放）
- `nonce` 去重
- 签名一致性

---

## 4. 创建订单

接口：`POST /api/v1/orders`

核心字段：

- `merchant_order_no`（同 app 下唯一）
- `user_id`
- `points_type`
- `amount`
- `subject`
- `idempotency_key`
- `return_url`（可选）
- `mode`（可选，`direct`/`auth_capture`）

成功后返回 `checkout_url`。

---

## 5. 收银台跳转

商户前端跳转：

```js
window.location.href = checkoutUrlFromBackend
```

收银台流程：

1. `GET /checkout/page` 获取订单与余额
2. 用户确认后 `POST /checkout/confirm`
3. 成功页展示支付结果
4. 若有 `return_url`，执行自动回跳

---

## 6. 回跳与验签（生产）

### 6.1 白名单

`return_url` 的 host 必须在商户 `return_urls` 中，否则创建订单时返回 `4005`。

### 6.2 回跳参数

- `order_no`
- `status`
- `ts`
- `sign`

### 6.3 回跳签名

`sign = base64(hmac_sha256(notify_secret, order_no + "|" + status + "|" + ts))`

### 6.4 建议校验流程

1. 校验 `ts` 是否在允许时间窗内
2. 使用 `notify_secret` 校验 `sign`
3. 验签通过后再写业务状态
4. 与异步通知做最终一致性确认

---

## 7. 异步通知

事件类型：

- `payment.succeeded`
- `payment.cancelled`
- `payment.expired`
- `refund.succeeded`
- `refund.failed`

处理建议：

- 对 `notify_id` 做幂等
- 业务侧返回 HTTP 200 表示接收成功
- 失败后依赖平台重试机制

---

## 8. 用户中心（新增）

新增普通用户接口：

- `POST /api/v1/user/register`
- `POST /api/v1/user/login`
- `POST /api/v1/user/logout`
- `GET /api/v1/user/me`
- `GET /api/v1/user/accounts`
- `POST /api/v1/user/transfers`
- `GET /api/v1/user/transfers`

该能力用于用户自助登录、余额查看与用户间积分转账。

---

## 9. 常见问题与排障

### 9.1 checkout_url 过期

重新创建订单并使用新的 `idempotency_key`。

### 9.2 回跳失败

优先检查：

1. `return_url` 是否在白名单
2. `sign` 验签是否通过
3. 业务系统是否拦截了回跳参数

### 9.3 token_invalid / csrf_invalid

- `token_invalid`：token 过期或重复使用
- `csrf_invalid`：页面刷新后提交旧 CSRF

### 9.4 未收到异步通知

检查 `notify_url` 可达性、返回状态码、签名校验逻辑与通知重试记录。

---

## 10. 上线检查清单

1. 配置正确的 `app_id/app_secret`
2. 配置 `notify_url` 与 `notify_secret`
3. 配置 `return_urls` 白名单并联调
4. 全链路验证：下单 → 跳转 → 支付 → 回跳 → 异步通知
5. 对账与日志监控已接入

---

## 11. 可直接联调的示例代码

### 11.1 Node.js：生成签名并创建订单

```js
import crypto from "node:crypto";

const appId = process.env.POINTS_APP_ID;
const appSecret = process.env.POINTS_APP_SECRET;
const apiBase = "https://pay.kuank.top/api/v1";

function sign({ method, path, body }) {
  const timestamp = Math.floor(Date.now() / 1000).toString();
  const nonce = crypto.randomBytes(16).toString("hex");
  const payload = `${method}${path}${timestamp}${nonce}${body}`;
  const signature = crypto
    .createHmac("sha256", appSecret)
    .update(payload)
    .digest("base64");
  return { timestamp, nonce, signature };
}

async function createOrder() {
  const path = "/orders";
  const bodyObj = {
    app_id: appId,
    merchant_order_no: `M${Date.now()}`,
    user_id: "user_1001",
    points_type: "points",
    amount: 500,
    subject: "会员续费",
    return_url: "https://merchant.example.com/pay/return",
    mode: "direct",
    idempotency_key: `ik_${Date.now()}`
  };
  const body = JSON.stringify(bodyObj);
  const { timestamp, nonce, signature } = sign({ method: "POST", path: "/api/v1" + path, body });

  const resp = await fetch(apiBase + path, {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
      "X-App-Id": appId,
      "X-Timestamp": timestamp,
      "X-Nonce": nonce,
      "X-Signature": signature
    },
    body
  });
  const data = await resp.json();
  if (data.code !== 0) throw new Error(data.message);
  return data.data.checkout_url;
}
```

### 11.2 前端跳转（商户页面）

```js
// checkoutUrl 由商户服务端返回
window.location.href = checkoutUrl;
```

### 11.3 回跳验签（Node.js）

```js
import crypto from "node:crypto";

function verifyReturnSign({ orderNo, status, ts, sign, notifySecret }) {
  const payload = `${orderNo}|${status}|${ts}`;
  const expected = crypto
    .createHmac("sha256", notifySecret)
    .update(payload)
    .digest("base64");
  return crypto.timingSafeEqual(Buffer.from(sign), Buffer.from(expected));
}
```

### 11.4 通知验签（Node.js）

```js
import crypto from "node:crypto";

function verifyNotify({ rawBody, header, notifySecret }) {
  // header: t=1714309500,sig=xxxx
  const [tPart, sigPart] = header.split(",");
  const ts = tPart.split("=")[1];
  const sig = sigPart.split("=")[1];
  const payload = `${ts}.${rawBody}`;
  const expected = crypto
    .createHmac("sha256", notifySecret)
    .update(payload)
    .digest("base64");
  return crypto.timingSafeEqual(Buffer.from(sig), Buffer.from(expected));
}
```

### 11.5 cURL：创建订单（便于快速冒烟）

```bash
curl -X POST "https://pay.kuank.top/api/v1/orders" \
  -H "Content-Type: application/json" \
  -H "X-App-Id: <app_id>" \
  -H "X-Timestamp: <timestamp>" \
  -H "X-Nonce: <nonce>" \
  -H "X-Signature: <signature>" \
  -d '{
    "app_id":"<app_id>",
    "merchant_order_no":"M202604300001",
    "user_id":"user_1001",
    "points_type":"points",
    "amount":500,
    "subject":"会员续费",
    "idempotency_key":"ik_202604300001"
  }'
```
