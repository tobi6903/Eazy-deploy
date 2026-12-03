package pipeline

// Names of the Docker objects and work folders that Eazy-deploy creates.
const (
	imagePrefix     = "eazy-deploy-img-"
	containerPrefix = "eazy-deploy-cnt-"
	staticPrefix    = "eazy-deploy-static-"
	cloneDirName    = "eazy-deploy-clones"
)

// ImageName is the Docker image built for a server app deployment.
func ImageName(deploymentID string) string { return imagePrefix + deploymentID }

func containerName(deploymentID, replicaID string) string {
	return containerPrefix + shortID(deploymentID) + "-" + shortID(replicaID)
}

func shortID(id string) string {
	if len(id) > 8 {
		return id[:8]
	}
	return id
}
