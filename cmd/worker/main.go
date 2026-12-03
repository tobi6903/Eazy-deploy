package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"

	"github.com/hibiken/asynq"
	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
	"github.com/tobi6903/Eazy-deploy/internal/db"
	"github.com/tobi6903/Eazy-deploy/internal/helper"
	"github.com/tobi6903/Eazy-deploy/internal/models"
	"github.com/tobi6903/Eazy-deploy/internal/pipeline"
	"github.com/tobi6903/Eazy-deploy/internal/secrets"
	"github.com/tobi6903/Eazy-deploy/internal/tasks"
	"github.com/tobi6903/Eazy-deploy/internal/worker"
)

func main() {
	godotenv.Load()
	db.Init(os.Getenv("DATABASE_URL"))
	if err := secrets.Init(); err != nil {
		slog.Error("invalid ENV_ENCRYPTION_KEY", "error", err)
		os.Exit(1)
	}

	s3Client, err := helper.NewS3Client(helper.S3EndpointFromEnv(), os.Getenv("S3_ACCESS_KEY"), os.Getenv("S3_SECRET_KEY"))
	if err != nil {
		slog.Error("Failed to initialize S3 client", "error", err)
	} else {
		pipeline.InitS3Client(s3Client)
	}

	redisOpt := asynq.RedisClientOpt{Addr: redisAddr()}

	srv := asynq.NewServer(
		redisOpt,
		asynq.Config{
			Concurrency: 3,
			Queues: map[string]int{
				"default": 10,
			},
		},
	)

	slog.Info("starting Eazy-deploy Worker Node...")

	if err := srv.Run(asynq.HandlerFunc(deployWorkerOrchestrator)); err != nil {
		slog.Error("Could not run Asynq server", "error", err)
	}
}

func redisAddr() string {
	if addr := os.Getenv("REDIS_ADDR"); addr != "" {
		return addr
	}
	return "redis:6379"
}

func deployWorkerOrchestrator(ctx context.Context, t *asynq.Task) error {

	if t.Type() != tasks.TypeDeployApp {
		slog.Warn("Worker received unknown task type, skipping", "type", t.Type())
		return fmt.Errorf("unsupported task type: %s", asynq.SkipRetry)
	}

	var payload tasks.DeployPayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		return fmt.Errorf("failed to unmarshal payload: %v", asynq.SkipRetry)
	}

	slog.Info("Worker processing deployment", "deployment_id", payload.DeploymentID)

	var project models.Project
	var deployment models.Deployment

	if err := db.DB.First(&project, "id = ?", payload.ProjectID).Error; err != nil {
		return fmt.Errorf("failed to hydrate project: %w", err)
	}
	if err := db.DB.First(&deployment, "id = ?", payload.DeploymentID).Error; err != nil {
		return fmt.Errorf("failed to hydrate deployment: %w", err)
	}

	redisClient := redis.NewClient(&redis.Options{Addr: redisAddr()})
	defer redisClient.Close()

	logWriter := &worker.RedisLogWriter{
		Ctx:     context.Background(),
		Client:  redisClient,
		Channel: "logs:" + deployment.ID,
	}

	pipeline.RunDeployment(project, deployment, logWriter)

	redisClient.Publish(context.Background(), logWriter.Channel, "EOF_BUILD_COMPLETE")

	return nil
}
