package worker

import (
	"context"
	"encoding/json"
	"go-concurrent-mail/models"
	"go-concurrent-mail/repository"
	"go-concurrent-mail/utils"
	"log"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
	"golang.org/x/time/rate"
)

type WorkerManager struct {
	redisClient *redis.Client
	repo        repository.MailLogRepository
	mailChan    chan *models.MailLog
	workerCount int
	rateLimiter *rate.Limiter
	wg          sync.WaitGroup
}

func NewWorkerManager(redisClient *redis.Client, repo repository.MailLogRepository) *WorkerManager {
	// Initialize default rate limiter (will be updated or used with default)
	return &WorkerManager{
		redisClient: redisClient,
		repo:        repo,
		mailChan:    make(chan *models.MailLog, 100), // Buffer channel
	}
}

// StartWorkers initializes and runs all worker phases
func (wm *WorkerManager) StartWorkers(ctx context.Context) {
	// --- Initialize Rate Limiter ---
	rateLimitStr := os.Getenv("MAIL_RATE_LIMIT_PER_SEC")
	rateLimit, err := strconv.Atoi(rateLimitStr)
	if err != nil || rateLimit <= 0 {
		rateLimit = 10 // Default 10 emails per second
	}
	// Burst size can be same as rate or slightly higher. Let's keep it same as rate.
	wm.rateLimiter = rate.NewLimiter(rate.Limit(rateLimit), rateLimit)
	log.Printf("Rate Limiter initialized: %d emails/sec", rateLimit)

	// --- Phase 1: DB Fetcher ---
	wm.wg.Add(1)
	go wm.runDBFetcher(ctx)

	// --- Phase 2: Redis Consumer ---
	wm.wg.Add(1)
	go wm.runRedisConsumer(ctx)

	// --- Phase 3: Email Sender Worker Pool ---
	poolSizeStr := os.Getenv("WORKER_POOL_SIZE")
	poolSize, err := strconv.Atoi(poolSizeStr)
	if err != nil || poolSize <= 0 {
		poolSize = 5 // Default
	}
	wm.workerCount = poolSize

	// --- Phase 4: Stuck Email Cleaner ---
	wm.wg.Add(1)
	go wm.runStuckEmailCleaner(ctx)

	log.Printf("Starting %d email sender workers...", poolSize)
	for i := 0; i < poolSize; i++ {
		wm.wg.Add(1)
		go wm.runEmailSender(ctx, i)
	}

	log.Println("Workers started successfully")
}

func (wm *WorkerManager) Wait() {
	wm.wg.Wait()
}

// GetStats returns current worker stats
func (wm *WorkerManager) GetQueueSize(ctx context.Context) (int64, error) {
	return wm.redisClient.LLen(ctx, "email_queue").Result()
}

func (wm *WorkerManager) GetWorkerCount() int {
	return wm.workerCount
}

// Phase 1: DB Fetcher
// Periodically fetch pending emails from DB and push to Redis
func (wm *WorkerManager) runDBFetcher(ctx context.Context) {
	defer wm.wg.Done()
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			// Fetch 50 pending emails
			logs, err := wm.repo.FetchPendingAndMarkQueued(ctx, 10)
			if err != nil {
				log.Printf("DB Fetcher Error: %v", err)
				continue
			}

			if len(logs) == 0 {
				continue
			}

			log.Printf("DB Fetcher: Found %d pending emails", len(logs))

			// Log current Redis Queue Size
			qSize, _ := wm.redisClient.LLen(ctx, "email_queue").Result()
			log.Printf("Current Redis Queue Size: %d", qSize)

			// Push to Redis
			for _, mail := range logs {
				data, err := json.Marshal(mail)
				if err != nil {
					log.Printf("JSON Marshal Error: %v", err)
					// If fail, maybe we should mark as failed in DB?
					wm.repo.UpdateFailed(ctx, mail.ID, "Marshaling error")
					continue
				}

				if err := wm.redisClient.RPush(ctx, "email_queue", data).Err(); err != nil {
					log.Printf("Redis Push Error: %v", err)
					wm.repo.UpdateStatus(ctx, mail.ID, "pending") // Retry later
				}

			}
		}
	}
}

// Phase 2: Redis Consumer
// Blocking pop from Redis and send to Go Channel
func (wm *WorkerManager) runRedisConsumer(ctx context.Context) {
	defer wm.wg.Done()
	for {
		select {
		case <-ctx.Done():
			return
		default:
			// BLPOP from Redis queue "email_queue" with 0 timeout (infinite block)
			result, err := wm.redisClient.BLPop(ctx, 0, "email_queue").Result()
			if err != nil {
				if err != context.Canceled {
					log.Printf("Redis BLPop Error: %v", err)
					time.Sleep(1 * time.Second) // Backoff on error
				}
				continue
			}

			// result[0] is key, result[1] is value
			data := result[1]
			var mail models.MailLog
			if err := json.Unmarshal([]byte(data), &mail); err != nil {
				log.Printf("JSON Unmarshal Error: %v", err)
				continue
			}

			// Send to Internal Channel
			wm.mailChan <- &mail
		}
	}
}

// Phase 3: Email Sender
// Read from Channel, Send Email, Update DB
func (wm *WorkerManager) runEmailSender(ctx context.Context, workerID int) {
	defer wm.wg.Done()
	for {
		select {
		case <-ctx.Done():
			return
		case mail := <-wm.mailChan:
			// Apply Rate Limiting
			if err := wm.rateLimiter.Wait(ctx); err != nil {
				log.Printf("Worker %d Rate Limiter Wait Error: %v", workerID, err)
				continue
			}

			log.Printf("Worker %d: Sending email to %s (ID: %d)", workerID, mail.To, mail.ID)

			// Send Email via SMTP Relay (using our utility)
			err := utils.SendEmail(mail.To, mail.Subject, mail.Body)
			if err != nil {
				log.Printf("Worker %d Error sending email ID %d: %v", workerID, mail.ID, err)

				// Retry Logic (Max 3 retries = 4 total attempts)
				if mail.Attempt < 3 {
					log.Printf("Worker %d: Retrying email ID %d (Attempt %d -> %d)", workerID, mail.ID, mail.Attempt, mail.Attempt+1)
					wm.repo.UpdateRetry(ctx, mail.ID, mail.Attempt+1, err.Error())
				} else {
					log.Printf("Worker %d: Max retries reached for email ID %d. Marking failed.", workerID, mail.ID)
					wm.repo.UpdateFailed(ctx, mail.ID, err.Error())
				}
				continue
			}

			// Update DB status to 'sent'
			if err := wm.repo.UpdateSent(ctx, mail.ID); err != nil {
				log.Printf("Worker %d Failed to update DB for ID %d: %v", workerID, mail.ID, err)
			}
		}
	}
}

// Phase 4: Stuck Email Cleaner
// Periodically check for emails stuck in 'queued' status for too long
func (wm *WorkerManager) runStuckEmailCleaner(ctx context.Context) {
	defer wm.wg.Done()
	ticker := time.NewTicker(time.Minute) // Check every minute
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			// Reset emails stuck for more than 5 minutes
			// We use a separate context or the background one, but here we reuse ctx
			// Actually best to process even if cancelling? No, respect context.
			if err := wm.repo.ResetStuckEmails(ctx, 5*time.Minute); err != nil {
				log.Printf("Error resetting stuck emails: %v", err)
			}
		}
	}
}
