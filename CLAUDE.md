# CLAUDE.md

## 项目概述

Points Pay — 内部积分支付系统。Go 后端 + React 前端，PostgreSQL + Redis。

## 常用命令

```bash
# 编译 Linux 后端
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o bin/server cmd/server/main.go

# 本地开发
go run cmd/server/main.go                          # 启动后端
cd web && npm run dev                              # 启动前端 (localhost:5173)

# 前端构建
cd web && npm run build                            # 输出到 web/dist/

# 部署到服务器
scp -P 10086 bin/server root@103.233.252.172:/opt/pay/server
scp -P 10086 -r web/dist/* root@103.233.252.172:/opt/pay/
ssh -p 10086 root@103.233.252.172 "systemctl restart pay"

# 一行部署
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o bin/server cmd/server/main.go && cd web && npm run build && cd .. && scp -P 10086 bin/server root@103.233.252.172:/opt/pay/server && scp -P 10086 -r web/dist/* root@103.233.252.172:/opt/pay/ && ssh -p 10086 root@103.233.252.172 "systemctl restart pay"

# 验证
curl -s https://pay.kuank.top/health

# 服务器操作
ssh -p 10086 root@103.233.252.172 "systemctl status pay"   # 服务状态
ssh -p 10086 root@103.233.252.172 "journalctl -u pay -f"    # 查看日志
```

## 技术栈

- 后端: Go + Gin + sqlx + PostgreSQL + Redis
- 前端: React 18 + TypeScript + Vite
- 部署: Nginx 反向代理 + systemd

## 环境变量

服务启动时通过 `godotenv` 自动加载 `/opt/pay/.env`。无需手动 export。
