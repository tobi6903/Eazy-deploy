package pipeline

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDockerNames(t *testing.T) {
	require.Equal(t, "eazy-deploy-img-abc", ImageName("abc"))
	require.Equal(t, "eazy-deploy-cnt-11111111-22222222", containerName("11111111-aaaa", "22222222-bbbb"))
	require.Equal(t, "eazy-deploy-cnt-abc-def", containerName("abc", "def"), "short IDs must not panic")
}
