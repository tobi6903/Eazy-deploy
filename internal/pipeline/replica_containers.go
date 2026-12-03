package pipeline

import (
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/tobi6903/Eazy-deploy/internal/db"
	"github.com/tobi6903/Eazy-deploy/internal/models"
)

// ErrReplicaGone means the replica record was deleted (for example with its
// project) while its container was starting.
var ErrReplicaGone = errors.New("replica no longer exists")

// AttachContainer records a newly started container on its replica, setting
// status too unless it is empty. If it cannot be recorded, nothing would ever
// clean the container up, so it is removed here.
func AttachContainer(replicaID, containerID string, hostPort int, status string) error {
	fields := map[string]interface{}{"container_id": containerID, "internal_port": hostPort}
	if status != "" {
		fields["status"] = status
	}

	res := db.DB.Model(&models.Replica{}).Where("id = ?", replicaID).Updates(fields)
	err := res.Error
	if err == nil && res.RowsAffected == 0 {
		err = ErrReplicaGone
	}
	if err == nil {
		return nil
	}

	if rmErr := StopAndRemoveContainer(containerID); rmErr != nil {
		slog.Error("failed to remove untracked container", "container_id", containerID, "error", rmErr)
	}
	return fmt.Errorf("could not record container for replica %s: %w", replicaID, err)
}

// RemoveReplicaContainers removes the containers behind replicas whose records
// have been deleted. A failure is logged and does not stop the rest.
func RemoveReplicaContainers(replicas []models.Replica) {
	for _, replica := range replicas {
		// "pending-" IDs are placeholders: no container has been recorded yet.
		if replica.ContainerID == "" || strings.HasPrefix(replica.ContainerID, "pending-") {
			continue
		}
		if err := StopAndRemoveContainer(replica.ContainerID); err != nil {
			slog.Error("failed to remove replica container; remove it manually",
				"container_id", replica.ContainerID, "project_id", replica.ProjectID, "error", err)
		}
	}
}
