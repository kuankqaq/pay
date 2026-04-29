package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/redis/go-redis/v9"

	"github.com/kuank/pay/internal/model"
	"github.com/kuank/pay/internal/security"
	"github.com/kuank/pay/internal/store/postgres"
)

const (
	NotifyQueueKey       = "notify:queue"
	NotifyMaxRetries     = 15
	NotifyMaxAge         = 72 * time.Hour
	NotifyWorkerCount    = 5
	NotifyConnectTimeout = 10 * time.Second
	NotifyReadTimeout    = 30 * time.Second
)

var retryDelays = []time.Duration{
	1 * time.Minute,
	5 * time.Minute,
	15 * time.Minute,
	30 * time.Minute,
	1 * time.Hour,
	2 * time.Hour,
	4 * time.Hour,
	8 * time.Hour,
}

type NotifyWorker struct {
	DB    *sqlx.DB
	Redis *redis.Client
	HTTP  *http.Client
}

func NewNotifyWorker(db *sqlx.DB, redisClient *redis.Client) *NotifyWorker {
	return &NotifyWorker{
		DB:    db,
		Redis: redisClient,
		HTTP: &http.Client{
			Timeout: NotifyConnectTimeout + NotifyReadTimeout,
		},
	}
}

// Start launches a pool of notification worker goroutines.
func (w *NotifyWorker) Start(ctx context.Context) {
	for i := 0; i < NotifyWorkerCount; i++ {
		go w.workerLoop(ctx, i)
	}
	// Backup scheduler: poll DB for pending notifications every 30s
	go w.schedulerLoop(ctx)
}

func (w *NotifyWorker) workerLoop(ctx context.Context, id int) {
	log.Printf("[NotifyWorker %d] started", id)
	for {
		select {
		case <-ctx.Done():
			log.Printf("[NotifyWorker %d] stopped", id)
			return
		default:
			result, err := w.Redis.BLPop(ctx, 5*time.Second, NotifyQueueKey).Result()
			if err == redis.Nil || err != nil {
				continue
			}
			if len(result) < 2 {
				continue
			}
			var payload NotifyJob
			if err := json.Unmarshal([]byte(result[1]), &payload); err != nil {
				log.Printf("[NotifyWorker %d] failed to unmarshal job: %v", id, err)
				continue
			}
			w.processNotification(id, &payload)
		}
	}
}

func (w *NotifyWorker) schedulerLoop(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.processPendingFromDB()
		}
	}
}

func (w *NotifyWorker) processPendingFromDB() {
	var pending []struct {
		ID             int64           `db:"id"`
		OrderNo        string          `db:"order_no"`
		AppID          string          `db:"app_id"`
		NotifyURL      string          `db:"notify_url"`
		MerchantOrderNo string         `db:"merchant_order_no"`
		UserID         string          `db:"user_id"`
		PointsType     string          `db:"points_type"`
		Amount         int64           `db:"amount"`
		Status         string          `db:"status"`
		Mode           string          `db:"mode"`
		Metadata       json.RawMessage `db:"metadata"`
		PaidAt         *time.Time      `db:"paid_at"`
		NotifyCount    int             `db:"notify_count"`
	}

	err := w.DB.Select(&pending, `
		SELECT id, order_no, app_id, notify_url, merchant_order_no,
		       user_id, points_type, amount, status, mode, metadata, paid_at, notify_count
		FROM points_orders
		WHERE notify_status = 'pending'
		  AND notify_next_at <= now()
		LIMIT 100
	`)
	if err != nil {
		log.Printf("[NotifyScheduler] query error: %v", err)
		return
	}

	for _, p := range pending {
		job := NotifyJob{
			OrderID:        p.ID,
			OrderNo:        p.OrderNo,
			AppID:          p.AppID,
			MerchantOrderNo: p.MerchantOrderNo,
			UserID:         p.UserID,
			PointsType:     p.PointsType,
			Amount:         p.Amount,
			Status:         p.Status,
			Mode:           p.Mode,
			Metadata:       p.Metadata,
			PaidAt:         p.PaidAt,
			NotifyURL:      p.NotifyURL,
			RetryCount:     p.NotifyCount,
		}
		w.processNotification(-1, &job)
	}
}

type NotifyJob struct {
	OrderID         int64           `json:"order_id"`
	OrderNo         string          `json:"order_no"`
	AppID           string          `json:"app_id"`
	MerchantOrderNo string          `json:"merchant_order_no"`
	UserID          string          `json:"user_id"`
	PointsType      string          `json:"points_type"`
	Amount          int64           `json:"amount"`
	Status          string          `json:"status"`
	Mode            string          `json:"mode"`
	Metadata        json.RawMessage `json:"metadata"`
	PaidAt          *time.Time      `json:"paid_at"`
	NotifyURL       string          `json:"notify_url"`
	RetryCount      int             `json:"retry_count"`
}

func (w *NotifyWorker) processNotification(workerID int, job *NotifyJob) {
	// Check max retry
	if job.RetryCount >= NotifyMaxRetries {
		w.DB.Exec(`UPDATE points_orders SET notify_status = 'failed', updated_at = now() WHERE id = $1`, job.OrderID)
		log.Printf("[NotifyWorker %d] max retries reached for order %s", workerID, job.OrderNo)
		return
	}

	// Get merchant app for notify_secret and notify_url
	app, err := postgres.GetMerchantApp(w.DB, job.AppID)
	if err != nil {
		log.Printf("[NotifyWorker %d] failed to get app %s: %v", workerID, job.AppID, err)
		return
	}

	notifyURL := job.NotifyURL
	if notifyURL == "" {
		notifyURL = app.NotifyURL
	}
	if notifyURL == "" {
		w.DB.Exec(`UPDATE points_orders SET notify_status = 'skipped', updated_at = now() WHERE id = $1`, job.OrderID)
		return
	}

	// Determine notify type
	notifyType := getNotifyType(job.Status)

	// Build payload
	notifyID := postgres.GenerateNotifyID()
	payload := model.NotifyPayload{
		NotifyID:        notifyID,
		NotifyType:      notifyType,
		OrderNo:         job.OrderNo,
		MerchantOrderNo: job.MerchantOrderNo,
		UserID:          job.UserID,
		PointsType:      job.PointsType,
		Amount:          job.Amount,
		Status:          job.Status,
		Mode:            job.Mode,
		PaidAt:          job.PaidAt,
		Metadata:        job.Metadata,
	}

	bodyBytes, _ := json.Marshal(payload)
	signature := security.GenerateNotifySignature(app.NotifySecret, bodyBytes)

	// Send HTTP POST
	start := time.Now()
	req, err := http.NewRequest("POST", notifyURL, bytes.NewReader(bodyBytes))
	if err != nil {
		w.recordFailure(job, notifyType, notifyURL, string(bodyBytes), 0, time.Since(start).Milliseconds())
		w.scheduleRetry(job)
		return
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Notify-Signature", signature)
	req.Header.Set("X-Notify-Id", notifyID)

	resp, err := w.HTTP.Do(req)
	durationMs := time.Since(start).Milliseconds()

	if err != nil {
		log.Printf("[NotifyWorker %d] HTTP error for order %s: %v", workerID, job.OrderNo, err)
		w.recordFailure(job, notifyType, notifyURL, string(bodyBytes), 0, durationMs)
		w.scheduleRetry(job)
		return
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	if resp.StatusCode == http.StatusOK {
		// Success
		w.recordSuccess(job, notifyType, notifyURL, string(bodyBytes), string(respBody), resp.StatusCode, durationMs)
		w.DB.Exec(`UPDATE points_orders SET notify_status = 'success', updated_at = now() WHERE id = $1`, job.OrderID)
		log.Printf("[NotifyWorker %d] notification success for order %s", workerID, job.OrderNo)
	} else {
		// Non-200: retry
		w.recordFailure(job, notifyType, notifyURL, string(bodyBytes), resp.StatusCode, durationMs)
		w.scheduleRetry(job)
		log.Printf("[NotifyWorker %d] notification failed for order %s, status=%d", workerID, job.OrderNo, resp.StatusCode)
	}
}

func (w *NotifyWorker) scheduleRetry(job *NotifyJob) {
	nextDelay := retryDelay(job.RetryCount)
	nextAt := time.Now().Add(nextDelay)

	_, err := w.DB.Exec(`
		UPDATE points_orders
		SET notify_status = 'pending',
		    notify_count = notify_count + 1,
		    notify_next_at = $1,
		    updated_at = now()
		WHERE id = $2
	`, nextAt, job.OrderID)
	if err != nil {
		log.Printf("[NotifyWorker] failed to schedule retry for order %s: %v", job.OrderNo, err)
	}
}

func (w *NotifyWorker) recordSuccess(job *NotifyJob, notifyType, notifyURL, reqBody, respBody string, respCode int, durationMs int64) {
	w.DB.Exec(`
		INSERT INTO notify_records (order_id, notify_type, notify_url, request_body, response_body, response_code, success, duration_ms)
		VALUES ($1, $2, $3, $4, $5, $6, true, $7)
	`, job.OrderID, notifyType, notifyURL, reqBody, respBody, respCode, durationMs)
}

func (w *NotifyWorker) recordFailure(job *NotifyJob, notifyType, notifyURL, reqBody string, respCode int, durationMs int64) {
	respBody := ""
	if respCode > 0 {
		respBody = fmt.Sprintf("HTTP %d", respCode)
	}
	w.DB.Exec(`
		INSERT INTO notify_records (order_id, notify_type, notify_url, request_body, response_body, response_code, success, duration_ms)
		VALUES ($1, $2, $3, $4, $5, $6, false, $7)
	`, job.OrderID, notifyType, notifyURL, reqBody, respBody, respCode, durationMs)
}

// EnqueueNotify pushes a notification job to Redis after a payment event.
func EnqueueNotify(redisClient *redis.Client, job *NotifyJob) error {
	jobBytes, err := json.Marshal(job)
	if err != nil {
		return err
	}
	return redisClient.RPush(context.Background(), NotifyQueueKey, string(jobBytes)).Err()
}

// RetryNotify manually retriggers a notification for an order.
func (w *NotifyWorker) RetryNotify(orderID int64) error {
	var o model.PointsOrder
	err := w.DB.Get(&o, `SELECT * FROM points_orders WHERE id = $1`, orderID)
	if err != nil {
		return err
	}

	job := &NotifyJob{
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
		RetryCount:      o.NotifyCount,
	}
	if o.NotifyURL != nil {
		job.NotifyURL = *o.NotifyURL
	}

	// Reset notify status to pending
	w.DB.Exec(`UPDATE points_orders SET notify_status = 'pending', notify_next_at = now(), updated_at = now() WHERE id = $1`, orderID)

	// Enqueue
	return EnqueueNotify(w.Redis, job)
}

func getNotifyType(orderStatus string) string {
	switch orderStatus {
	case model.StatusPaid:
		return model.NotifyPaymentSucceeded
	case model.StatusCancelled:
		return model.NotifyPaymentCancelled
	case model.StatusExpired:
		return model.NotifyPaymentExpired
	default:
		return model.NotifyPaymentSucceeded
	}
}

func retryDelay(retryCount int) time.Duration {
	if retryCount < len(retryDelays) {
		return retryDelays[retryCount]
	}
	return 8 * time.Hour
}
