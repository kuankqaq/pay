# Points Pay 部署文档

## 环境信息

| 项目 | 详情 |
|------|------|
| 服务器 | `103.233.252.172` |
| SSH | `ssh -p 10086 root@103.233.252.172` |
| 部署目录 | `/opt/pay` |
| 后端端口 | `8080` |
| 数据库 | PostgreSQL `localhost:5432` / 库 `crazu` / 用户 `CRazu` |
| Redis | `localhost:6379` |
| 域名 | `pay.kuank.top` |

---

## 更新部署步骤

### 1. 本地编译 Linux 后端

```bash
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o bin/server cmd/server/main.go
```

### 2. 构建前端

```bash
cd web && npm run build
```

### 3. 上传并重启

```bash
# 上传后端
scp -P 10086 bin/server root@103.233.252.172:/opt/pay/server

# 上传前端
scp -P 10086 -r web/dist/* root@103.233.252.172:/opt/pay/

# 重启服务 (systemd 会自动加载 /opt/pay/.env)
ssh -p 10086 root@103.233.252.172 "systemctl restart pay"

# 验证
curl -s https://pay.kuank.top/health
```

### 4. 一行部署（合并版）

```bash
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o bin/server cmd/server/main.go && \
cd web && npm run build && cd .. && \
scp -P 10086 bin/server root@103.233.252.172:/opt/pay/server && \
scp -P 10086 -r web/dist/* root@103.233.252.172:/opt/pay/ && \
ssh -p 10086 root@103.233.252.172 "systemctl restart pay" && \
curl -s https://pay.kuank.top/health
```

---

## 服务管理

服务器使用 systemd 管理后端进程：

```bash
systemctl restart pay   # 重启
systemctl stop pay      # 停止
systemctl start pay     # 启动
systemctl status pay    # 查看状态
journalctl -u pay -f    # 查看日志
```

服务配置文件：`/etc/systemd/system/pay.service`

---

## 查看日志

```bash
# 应用日志
ssh -p 10086 root@103.233.252.172 "journalctl -u pay -n 50"

# Nginx 日志
ssh -p 10086 root@103.233.252.172 "tail -50 /www/wwwlogs/pay.kuank.top.log"
```

---

## 宝塔 Nginx 配置

网站 → `pay.kuank.top` → 配置文件，在 `root` 行下方添加：

```nginx
# API 反向代理
location /api/ {
    proxy_pass http://127.0.0.1:8080;
    proxy_set_header Host $host;
    proxy_set_header X-Real-IP $remote_addr;
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
}

location /health {
    proxy_pass http://127.0.0.1:8080;
}

# SPA 路由回退
location / {
    try_files $uri $uri/ /index.html;
}
```

---

## 首次部署

```bash
# 创建目录
ssh -p 10086 root@103.233.252.172 "mkdir -p /opt/pay"

# 上传全部源文件
scp -P 10086 bin/server root@103.233.252.172:/opt/pay/
scp -P 10086 -r web/dist/* root@103.233.252.172:/opt/pay/
scp -P 10086 .env root@103.233.252.172:/opt/pay/
scp -P 10086 migrations/*.sql root@103.233.252.172:/opt/pay/migrations/

# 执行数据库迁移
ssh -p 10086 root@103.233.252.172 "/www/server/pgsql/bin/psql -h localhost -U CRazu -d crazu -f /opt/pay/migrations/000001_init.sql"

# 创建 systemd 服务
ssh -p 10086 root@103.233.252.172 'cat > /etc/systemd/system/pay.service << EOF
[Unit]
Description=Points Pay Server
After=network.target

[Service]
Type=simple
WorkingDirectory=/opt/pay
EnvironmentFile=/opt/pay/.env
ExecStart=/opt/pay/server
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
EOF
systemctl daemon-reload
systemctl enable pay
systemctl start pay'
```
