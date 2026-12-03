#!/bin/sh
# Moves an installation from the old "dploy" Docker names to the "eazy-deploy" ones.
#
#   sh scripts/migrate-docker-names.sh [--yes] [old-compose-project]
#
# It stops the old containers, COPIES their volumes to the new names and gives
# existing app images their new names. Old volumes, containers and images are
# kept, so you can go back. It never overwrites an existing new volume.
set -eu

NEW_PROJECT="${NEW_PROJECT:-eazy-deploy}"
HELPER_IMAGE="${HELPER_IMAGE:-alpine}"
ASSUME_YES=0
OLD_PROJECT=""
for arg in "$@"; do
  case "$arg" in
    --yes) ASSUME_YES=1 ;;
    -*) echo "Unknown option: $arg" >&2; exit 2 ;;
    *) OLD_PROJECT="$arg" ;;
  esac
done

fail() { echo "Error: $*" >&2; exit 1; }
docker info >/dev/null 2>&1 || fail "Docker is not running."

volume_exists() { docker volume inspect "$1" >/dev/null 2>&1; }

# The old project name is the folder dploy was started from, such as "dploy-master".
if [ -z "$OLD_PROJECT" ]; then
  found=$(docker volume ls --format '{{.Name}}' | sed -nE 's/^(.+)_dploy_(pg|redis|minio)_data$/\1/p' | sort -u)
  [ -n "$found" ] || fail "No old dploy volumes found. Nothing to migrate."
  if [ "$(printf '%s\n' "$found" | wc -l | tr -d ' ')" != "1" ]; then
    fail "Several old installations found: $(echo $found). Run again with the one to migrate."
  fi
  OLD_PROJECT="$found"
fi

KINDS=""
for kind in pg redis minio; do
  volume_exists "${OLD_PROJECT}_dploy_${kind}_data" || continue
  new="${NEW_PROJECT}_${kind}_data"
  if volume_exists "$new"; then
    fail "$new already exists, so nothing was changed. If it is an empty leftover from starting the new version too early, run 'docker compose down', remove it with 'docker volume rm $new', then run this again."
  fi
  KINDS="$KINDS $kind"
done
[ -n "$KINDS" ] || fail "No volumes found for old project '$OLD_PROJECT'."

echo "Old project: $OLD_PROJECT"
echo "New project: $NEW_PROJECT"
echo "Volumes to copy:$KINDS"
echo "The old containers will be stopped. Nothing old is deleted."
if [ "$ASSUME_YES" != "1" ]; then
  printf 'Continue? [y/N] '
  read -r answer || answer=""
  case "$answer" in y | Y | yes) ;; *) echo "Cancelled."; exit 1 ;; esac
fi

# Fetch the helper before stopping anything.
docker image inspect "$HELPER_IMAGE" >/dev/null 2>&1 || docker pull -q "$HELPER_IMAGE" >/dev/null

OLD_CONTAINERS=$(docker ps -q --filter "label=com.docker.compose.project=$OLD_PROJECT")
if [ -n "$OLD_CONTAINERS" ]; then
  echo "Stopping old containers..."
  # shellcheck disable=SC2086
  docker stop $OLD_CONTAINERS >/dev/null
fi

# If anything fails, remove only the half-made volumes this run created.
CREATED=""
cleanup() {
  status=$?
  if [ "$status" -ne 0 ] && [ -n "$CREATED" ]; then
    echo "Migration failed. Removing the new volumes made by this run; old data is untouched." >&2
    # shellcheck disable=SC2086
    docker volume rm $CREATED >/dev/null 2>&1 || true
    echo "Restart the old containers with: docker start \$(docker ps -aq --filter label=com.docker.compose.project=$OLD_PROJECT)" >&2
  fi
}
trap cleanup EXIT

# A listing of every file with its size and owner, used to check each copy.
manifest='cd /data && find . -exec stat -c "%n %F %u:%g %a" {} + | sort && find . -type f -exec md5sum {} + | sort'

for kind in $KINDS; do
  old="${OLD_PROJECT}_dploy_${kind}_data"
  new="${NEW_PROJECT}_${kind}_data"
  echo "Copying $old -> $new"
  docker volume create \
    --label "com.docker.compose.project=$NEW_PROJECT" \
    --label "com.docker.compose.volume=${kind}_data" "$new" >/dev/null
  CREATED="$CREATED $new"
  docker run --rm -v "$old:/from:ro" -v "$new:/to" "$HELPER_IMAGE" sh -c 'cp -a /from/. /to/'
  before=$(docker run --rm -v "$old:/data:ro" "$HELPER_IMAGE" sh -c "$manifest")
  after=$(docker run --rm -v "$new:/data:ro" "$HELPER_IMAGE" sh -c "$manifest")
  [ "$before" = "$after" ] || fail "The copy of $old does not match the original."
done

# Rollback and crash recovery look for app images under the new name.
for image in $(docker images --format '{{.Repository}}:{{.Tag}}' | grep '^dploy-img-' || true); do
  docker tag "$image" "eazy-deploy-img-${image#dploy-img-}"
  echo "Tagged ${image%:latest} as eazy-deploy-img-..."
done

trap - EXIT
cat <<DONE

Migration finished and every copy was checked.

Start the new version:
    docker compose up -d --build

To go back instead:
    docker compose down
    docker start \$(docker ps -aq --filter label=com.docker.compose.project=$OLD_PROJECT)
    (use the old docker-compose.yml for any later rebuild of the old version)

Apps that are already running keep their old container names until they are redeployed.
Once you are satisfied, you can delete the old containers and ${OLD_PROJECT}_dploy_* volumes.
DONE
