package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
	"github.com/redis/go-redis/v9"

	"github.com/kuank/pay/internal/config"
	"github.com/kuank/pay/internal/middleware"
	"github.com/kuank/pay/internal/model"
	"github.com/kuank/pay/internal/service"
	"github.com/kuank/pay/internal/store/postgres"
)

func main() {
	cfg := config.Load()

	db, err := postgres.Connect(cfg.DSN())
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer db.Close()
	log.Println("connected to PostgreSQL")

	redisClient := redis.NewClient(&redis.Options{
		Addr:     cfg.RedisAddr,
		Password: cfg.RedisPassword,
		DB:       cfg.RedisDB,
	})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := redisClient.Ping(ctx).Err(); err != nil {
		log.Fatalf("failed to connect to Redis: %v", err)
	}
	log.Println("connected to Redis")

	h := service.NewHandler(db, redisClient, cfg.CheckoutSecret, cfg.CheckoutBaseURL, cfg.OrderExpireMins)
	adminSvc := service.NewAdminService(db, cfg.JWTSecret, redisClient)
	userSvc := service.NewUserService(db, redisClient, service.UserSSOConfig{
		Issuer:              cfg.SSOIssuer,
		ClientID:            cfg.SSOClientID,
		RedirectURI:         cfg.SSORedirectURI,
		Scope:               cfg.SSOScope,
		SuccessRedirectBase: cfg.CheckoutBaseURL,
	})

	notifyCtx, notifyCancel := context.WithCancel(context.Background())
	defer notifyCancel()
	notifyWorker := service.NewNotifyWorker(db, redisClient)
	notifyWorker.Start(notifyCtx)
	log.Println("notification worker started")

	go runOrderExpiry(db, redisClient, 60*time.Second)

	router := gin.New()
	router.Use(middleware.RequestID())
	router.Use(middleware.Logger())
	router.Use(middleware.Recovery())

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "points-pay"})
	})

	api := router.Group("/api/v1")
	{
		checkout := api.Group("/checkout")
		{
			checkout.GET("/page", h.GetCheckoutPage)
			checkout.POST("/confirm", h.ConfirmPayment)
		}

		merchant := api.Group("/")
		merchant.Use(middleware.SignVerifyMiddleware(redisClient))
		{
			merchant.POST("/orders", h.CreateOrder)
			merchant.GET("/orders/:order_no", h.QueryOrder)
			merchant.GET("/orders/merchant/:merchant_order_no", h.QueryOrderByMerchantNo)
			merchant.POST("/orders/:order_no/cancel", h.CancelOrder)
			merchant.POST("/orders/:order_no/capture", h.CaptureOrder)
			merchant.POST("/refunds", h.CreateRefund)
			merchant.GET("/refunds/:refund_no", h.QueryRefund)
			merchant.GET("/accounts/:user_id/balance", h.QueryAccountBalance)
			merchant.GET("/accounts/:user_id/ledger", h.QueryAccountLedger)
		}

		admin := api.Group("/admin")
		{
			admin.POST("/login", adminSvc.HandleLogin)
			admin.POST("/logout", adminSvc.HandleLogout)
			admin.Use(middleware.AdminAuth(cfg.JWTSecret, redisClient))
			{
				admin.GET("/me", adminSvc.HandleCurrentUser)
				admin.GET("/dashboard", adminSvc.HandleDashboard)
				admin.GET("/orders", middleware.RequireRole(model.RoleOperator, model.RoleSuperAdmin), adminSvc.HandleSearchOrders)
				admin.POST("/adjust", middleware.RequireRole(model.RoleSuperAdmin), adminSvc.HandleManualAdjust)
				admin.GET("/audit", middleware.RequireRole(model.RoleOperator, model.RoleSuperAdmin), adminSvc.HandleAuditLog)
				admin.GET("/accounts/:user_id", middleware.RequireRole(model.RoleOperator, model.RoleSuperAdmin), adminSvc.HandleGetAccount)
				admin.GET("/apps", middleware.RequireRole(model.RoleOperator, model.RoleSuperAdmin), adminSvc.HandleListApps)
				admin.POST("/apps", middleware.RequireRole(model.RoleSuperAdmin), adminSvc.HandleCreateApp)
				admin.PUT("/apps/:app_id", middleware.RequireRole(model.RoleSuperAdmin), adminSvc.HandleUpdateApp)
				admin.POST("/apps/:app_id/status", middleware.RequireRole(model.RoleSuperAdmin), adminSvc.HandleUpdateAppStatus)
				admin.DELETE("/apps/:app_id", middleware.RequireRole(model.RoleSuperAdmin), adminSvc.HandleDeleteApp)
			}
		}

		user := api.Group("/user")
		{
			user.POST("/register", userSvc.HandleRegister)
			user.POST("/login", userSvc.HandleLogin)
			user.POST("/logout", userSvc.HandleLogout)
			user.GET("/sso/login", userSvc.HandleSSOLogin)
			user.GET("/sso/callback", userSvc.HandleSSOCallback)
			user.Use(middleware.UserAuth(redisClient))
			{
				user.GET("/me", userSvc.HandleCurrentUser)
				user.GET("/accounts", userSvc.HandleAccounts)
				user.POST("/transfers", userSvc.HandleTransfer)
				user.GET("/transfers", userSvc.HandleTransferList)
			}
		}
	}

	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.ServerPort),
		Handler: router,
	}

	go func() {
		log.Printf("server starting on port %d", cfg.ServerPort)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("shutting down...")

	notifyCancel()
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("server forced to shutdown: %v", err)
	}
	log.Println("server stopped")
}

func runOrderExpiry(db *sqlx.DB, redis *redis.Client, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for range ticker.C {
		orders, err := postgres.ExpireOrders(db)
		if err != nil {
			log.Printf("[Expiry] error: %v", err)
			continue
		}
		for _, o := range orders {
			log.Printf("[Expiry] order %s expired", o.OrderNo)
			notifyURL := ""
			if o.NotifyURL != nil {
				notifyURL = *o.NotifyURL
			}
			job := &service.NotifyJob{
				OrderID:         o.ID,
				OrderNo:         o.OrderNo,
				AppID:           o.AppID,
				MerchantOrderNo: o.MerchantOrderNo,
				UserID:          o.UserID,
				PointsType:      o.PointsType,
				Amount:          o.Amount,
				Status:          o.Status,
				Mode:            o.Mode,
				Metadata:        o.Metadata,
				PaidAt:          o.PaidAt,
				NotifyURL:       notifyURL,
			}
			service.EnqueueNotify(redis, job)
		}
	}
}
