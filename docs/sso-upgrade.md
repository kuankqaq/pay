# SSO Upgrade Commands

Run on the Linux server from `/opt/pay`.

```bash
cd /opt/pay

npm --prefix web install
npm --prefix web run build

/www/server/pgsql/bin/psql -h localhost -U CRazu -d crazu -f migrations/000004_backfill_user_default_accounts.sql

/www/server/pgsql/bin/psql -h localhost -U CRazu -d crazu -c "UPDATE user_accounts SET email = 'user@example.com' WHERE username = 'old_username';"

go mod download
GOOS=linux GOARCH=amd64 go build -o server-linux ./cmd/server

kill $(lsof -t -i:8080) 2>/dev/null || true
nohup ./server-linux > /var/log/pay.log 2>&1 &
curl -s http://127.0.0.1:8080/health
```

Required `.env` values:

```env
SSO_ISSUER=http://localhost:6001
SSO_CLIENT_ID=points-pay
SSO_REDIRECT_URI=https://pay.kuank.top/api/v1/user/sso/callback
SSO_SCOPE=openid profile email
CHECKOUT_BASE_URL=https://pay.kuank.top
```

If Go reports `no required module provides package github.com/joho/godotenv`:

```bash
go get github.com/joho/godotenv@v1.5.1
go mod tidy
GOOS=linux GOARCH=amd64 go build -o server-linux ./cmd/server
```
