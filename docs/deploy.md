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

### 3. 上传 + 重启

```bash
# 停止旧进程
ssh -p 10086 root@103.233.252.172 "kill \$(lsof -t -i:8080) 2>/dev/null; sleep 1"

# 上传后端
scp -P 10086 bin/server root@103.233.252.172:/opt/pay/server

# 上传前端
scp -P 10086 -r web/dist/* root@103.233.252.172:/opt/pay/

# 启动服务 (godotenv 自动加载 /opt/pay/.env)
ssh -p 10086 root@103.233.252.172 "cd /opt/pay && nohup ./server > /var/log/pay.log 2>&1 &"

# 验证
curl -s https://pay.kuank.top/health
```

### 4. 一行部署（合并版）

```bash
ssh -p 10086 root@103.233.252.172 "kill \$(lsof -t -i:8080) 2>/dev/null; sleep 1" && \
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o bin/server cmd/server/main.go && \
cd web && npm run build && cd .. && \
scp -P 10086 bin/server root@103.233.252.172:/opt/pay/server && \
scp -P 10086 -r web/dist/* root@103.233.252.172:/opt/pay/ && \
ssh -p 10086 root@103.233.252.172 "cd /opt/pay && nohup ./server > /var/log/pay.log 2>&1 &" && \
curl -s https://pay.kuank.top/health
```

---

## 其他操作

### 只更新后端

```bash
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o bin/server cmd/server/main.go && \
ssh -p 10086 root@103.233.252.172 "kill \$(lsof -t -i:8080) 2>/dev/null; sleep 1" && \
scp -P 10086 bin/server root@103.233.252.172:/opt/pay/server && \
ssh -p 10086 root@103.233.252.172 "cd /opt/pay && nohup ./server > /var/log/pay.log 2>&1 &"
```

### 只更新前端

```bash
cd web && npm run build && \
scp -P 10086 -r dist/* root@103.233.252.172:/opt/pay/
```

### 数据库迁移

```bash
ssh -p 10086 root@103.233.252.172 "/www/server/pgsql/bin/psql -h localhost -U CRazu -d crazu -f /opt/pay/migrations/000001_init.sql"
```

---

## 查看日志

```bash
# 应用日志
ssh -p 10086 root@103.233.252.172 "tail -50 /var/log/pay.log"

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
ssh -p 10086 root@103.233.252.172 "mkdir -p /opt/pay /opt/pay/migrations"

# 编译并上传
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o bin/server cmd/server/main.go
cd web && npm run build && cd ..
scp -P 10086 bin/server root@103.233.252.172:/opt/pay/
scp -P 10086 -r web/dist/* root@103.233.252.172:/opt/pay/
scp -P 10086 .env root@103.233.252.172:/opt/pay/
scp -P 10086 migrations/*.sql root@103.233.252.172:/opt/pay/migrations/

# 执行数据库迁移
ssh -p 10086 root@103.233.252.172 "/www/server/pgsql/bin/psql -h localhost -U CRazu -d crazu -f /opt/pay/migrations/000001_init.sql"

# 启动服务 (godotenv 自动加载 .env)
ssh -p 10086 root@103.233.252.172 "cd /opt/pay && nohup ./server > /var/log/pay.log 2>&1 &"
```
