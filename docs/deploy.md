# Points Pay 部署文档

## 环境信息

| 项目 | 详情 |
|------|------|
| 服务器 | `103.233.252.172` |
| SSH | `ssh -p 10086 root@103.233.252.172` |
| 源码目录 | `/opt/pay` |
| 部署目录 | `/opt/pay` |
| 后端端口 | `8080` |
| 数据库 | PostgreSQL `localhost:5432` / 库 `crazu` / 用户 `CRazu` |
| Redis | `localhost:6379` |
| 域名 | `pay.kuank.top` |

---

## 更新部署步骤

本地修改代码后，上传变更文件到服务器，然后一行命令完成编译和重启。

### 1. 上传变更文件

```bash
# 上传后端源文件
scp -P 10086 -r internal/* root@103.233.252.172:/opt/pay/internal/
scp -P 10086 cmd/server/main.go root@103.233.252.172:/opt/pay/cmd/server/

# 上传前端源文件
scp -P 10086 -r web/src/* root@103.233.252.172:/opt/pay/web/src/

# 上传迁移文件（有变更时）
scp -P 10086 migrations/*.sql root@103.233.252.172:/opt/pay/migrations/

# 上传配置文件（有变更时）
scp -P 10086 .env root@103.233.252.172:/opt/pay/
```

### 2. 编译 + 部署 + 重启（一行命令）

```bash
ssh -p 10086 root@103.233.252.172 "export PATH=\$PATH:/usr/local/go/bin && cd /opt/pay && GOPROXY=https://goproxy.cn,direct go build -o /opt/pay/server cmd/server/main.go && cd web && npm run build && cp -r dist/* /opt/pay && pkill server; cd /opt/pay && nohup ./server > /var/log/pay.log 2>&1 &"
```

### 3. 验证

```bash
curl -s http://pay.kuank.top/health
```

---

## 单独操作

### 只更新后端

```bash
ssh -p 10086 root@103.233.252.172 "export PATH=\$PATH:/usr/local/go/bin && cd /opt/pay && GOPROXY=https://goproxy.cn,direct go build -o /opt/pay/server cmd/server/main.go && pkill server; cd /opt/pay && nohup ./server > /var/log/pay.log 2>&1 &"
```

### 只更新前端

```bash
ssh -p 10086 root@103.233.252.172 "cd /opt/pay/web && npm run build && cp -r dist/* /opt/pay/"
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

首次部署需要先把源码上传到服务器：

```bash
# 创建目录
ssh -p 10086 root@103.233.252.172 "mkdir -p /opt/pay/cmd/server /opt/pay/internal /opt/pay/web /opt/pay/migrations"

# 上传全部源文件
scp -P 10086 -r internal/* root@103.233.252.172:/opt/pay/internal/
scp -P 10086 cmd/server/main.go root@103.233.252.172:/opt/pay/cmd/server/
scp -P 10086 -r web/src web/package.json web/tsconfig.json web/vite.config.ts web/index.html root@103.233.252.172:/opt/pay/web/
scp -P 10086 migrations/*.sql root@103.233.252.172:/opt/pay/migrations/
scp -P 10086 go.mod go.sum .env root@103.233.252.172:/opt/pay/

# 服务器上安装依赖并执行迁移
ssh -p 10086 root@103.233.252.172 "cd /opt/pay/web && npm install && cd /opt/pay && /www/server/pgsql/bin/psql -h localhost -U CRazu -d crazu -f migrations/000001_init.sql"
```
