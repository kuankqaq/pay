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
ssh -p 10086 root@103.233.252.172 "kill \$(lsof -t -i:8080) 2>/dev/null; sleep 1"
scp -P 10086 bin/server root@103.233.252.172:/opt/pay/server
scp -P 10086 -r web/dist/* root@103.233.252.172:/opt/pay/
ssh -p 10086 root@103.233.252.172 "cd /opt/pay && nohup ./server > /var/log/pay.log 2>&1 &"

# 一行部署
ssh -p 10086 root@103.233.252.172 "kill \$(lsof -t -i:8080) 2>/dev/null; sleep 1" && GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o bin/server cmd/server/main.go && cd web && npm run build && cd .. && scp -P 10086 bin/server root@103.233.252.172:/opt/pay/server && scp -P 10086 -r web/dist/* root@103.233.252.172:/opt/pay/ && ssh -p 10086 root@103.233.252.172 "cd /opt/pay && nohup ./server > /var/log/pay.log 2>&1 &"

# 验证
curl -s https://pay.kuank.top/health

# 查看日志
ssh -p 10086 root@103.233.252.172 "tail -50 /var/log/pay.log"
```

## 技术栈

- 后端: Go + Gin + sqlx + PostgreSQL + Redis
- 前端: React 18 + TypeScript + Vite
- 部署: Nginx 反向代理 + nohup

## 环境变量

服务启动时通过 `godotenv` 自动加载 `/opt/pay/.env`。无需手动 export。
