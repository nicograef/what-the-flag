#!/usr/bin/env bash
# prod-ship.sh — One release from the dev checkout: tag, images, pin, deploy, health
#
# Usage (VERSION and DOMAIN are required):
#   make prod-ship VERSION=X.Y.Z DOMAIN=example.com
#   make prod-ship VERSION=X.Y.Z DOMAIN=example.com DRY_RUN=1   # runs the checks, prints the changes
#
# What it does:
#   0. Refuses changes to docker-compose.prod.yml, an existing tag, and a PROD_DIR that is no clean
#      main checkout tracking origin/main and behind it.
#   1. Checks main against origin and CI on HEAD, waiting for a running CI, then pushes the tag vX.Y.Z.
#   2. Waits for the tag's release.yml run, which builds the images.
#   3. Pins the three app images to vX.Y.Z, commits only docker-compose.prod.yml and pushes main.
#   4. Pulls PROD_DIR and runs its `make prod-deploy`.
#   5. Polls https://DOMAIN/api/health, prints the running images and checks the backend runs vX.Y.Z.
#
# DRY_RUN=1 runs every read-only check and prints the tag push, commit, push, pull and deploy instead.
set -Eeuo pipefail

# ── Configuration ──
VERSION="${VERSION:-}"
DOMAIN="${DOMAIN:-}"
PROD_DIR="${PROD_DIR:-/opt/what-the-flag}"
DRY_RUN="${DRY_RUN:-}"
MAKE="${MAKE:-make}"
RELEASE_TIMEOUT="${RELEASE_TIMEOUT:-300}"   # seconds to wait for the tag's release.yml run to appear
HEALTH_TRIES="${HEALTH_TRIES:-20}"          # health polls, 3 s apart

PROD_FILE="docker-compose.prod.yml"
IMAGE_PATTERN='ghcr\.io/nicograef/what-the-flag-(migrate|backend|edge):v[0-9]+\.[0-9]+\.[0-9]+'

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

STAGE="0 (checks)"
RESUME="Nothing was changed. Fix the cause and rerun."

log()   { echo -e "${GREEN}[INFO]${NC}  $*"; }
warn()  { echo -e "${YELLOW}[WARN]${NC}  $*"; }
error() {
  echo -e "${RED}[ERROR]${NC} Stage $STAGE: $*" >&2
  echo -e "${RED}[ERROR]${NC} Resume: $RESUME" >&2
  exit 1
}

# stage NUMBER NAME RESUME — names the stage a failure reports and how to finish by hand from there.
stage() {
  STAGE="$1 ($2)"
  RESUME="$3"
  log "── Stage $STAGE ──"
}

# Any other failing command reports its stage too; a subshell leaves the report to its parent.
trap '[[ $BASH_SUBSHELL -gt 0 ]] || error "command failed: $BASH_COMMAND"' ERR

# run CMD… — runs a mutating command, or prints it under DRY_RUN=1.
run() {
  if [[ "$DRY_RUN" == 1 ]]; then
    printf '%b[DRY_RUN]%b ' "$YELLOW" "$NC"
    printf '%q ' "$@"
    echo
  else
    "$@"
  fi
}

# ── Stage 0: checks that change nothing ──
[[ "$VERSION" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || error "set VERSION=X.Y.Z (got '$VERSION')"
[[ -n "$DOMAIN" ]] || error "set DOMAIN, the production host, such as DOMAIN=what-the-flag.de"
[[ -z "$DRY_RUN" || "$DRY_RUN" == 1 ]] || error "DRY_RUN must be 1 or unset (got '$DRY_RUN')"
TAG="v$VERSION"
if [[ "$DRY_RUN" == 1 ]]; then
  warn "DRY_RUN=1: the tag push, commit, push, pull and deploy are printed, not run."
fi

for tool in git gh curl jq docker; do
  command -v "$tool" >/dev/null 2>&1 || error "$tool is not installed."
done

cd "$(git rev-parse --show-toplevel)"

BRANCH="$(git rev-parse --abbrev-ref HEAD)"
[[ "$BRANCH" == main ]] || error "must be on main (currently on $BRANCH)"
git diff --quiet HEAD -- "$PROD_FILE" || error "$PROD_FILE has uncommitted changes; commit or drop them first."
[[ "$(grep -cE "$IMAGE_PATTERN" "$PROD_FILE")" == 3 ]] || error "$PROD_FILE does not pin exactly three app images."

if git rev-parse -q --verify "refs/tags/$TAG" >/dev/null; then
  error "tag $TAG already exists locally."
fi
# --exit-code: 0 the tag exists, 2 it does not, anything else origin did not answer.
REMOTE_RC=0
git ls-remote --exit-code --tags origin "refs/tags/$TAG" >/dev/null || REMOTE_RC=$?
case "$REMOTE_RC" in
  0) error "tag $TAG already exists on origin." ;;
  2) ;;
  *) error "cannot reach origin (git ls-remote exited $REMOTE_RC)." ;;
esac

git fetch --quiet origin main
SHA="$(git rev-parse HEAD)"
[[ "$SHA" == "$(git rev-parse origin/main)" ]] || error "main differs from origin/main; push or pull first."

git -C "$PROD_DIR" rev-parse --is-inside-work-tree >/dev/null 2>&1 || error "PROD_DIR=$PROD_DIR is not a git checkout."
PROD_BRANCH="$(git -C "$PROD_DIR" rev-parse --abbrev-ref HEAD)"
[[ "$PROD_BRANCH" == main ]] || error "$PROD_DIR is on $PROD_BRANCH, not main."
[[ -z "$(git -C "$PROD_DIR" status --porcelain)" ]] || error "$PROD_DIR has uncommitted changes."
PROD_UPSTREAM="$(git -C "$PROD_DIR" rev-parse --abbrev-ref '@{u}' 2>/dev/null || true)"
[[ "$PROD_UPSTREAM" == origin/main ]] || error "$PROD_DIR tracks '$PROD_UPSTREAM', not origin/main."
git merge-base --is-ancestor "$(git -C "$PROD_DIR" rev-parse HEAD)" origin/main \
  || error "$PROD_DIR's HEAD is not an ancestor of origin/main; a pull would not fast-forward."

# ── Stage 1: CI on HEAD, then the tag ──
stage 1 "CI and tag" "Nothing was changed. Fix the cause and rerun."
CI_RUN="$(gh run list --workflow ci.yml --branch main --event push --commit "$SHA" \
  --json databaseId,status,conclusion --jq '.[0] // empty')"
[[ -n "$CI_RUN" ]] || error "no CI push run on main for $SHA."
CI_ID="$(jq -r .databaseId <<<"$CI_RUN")"
if [[ "$(jq -r .status <<<"$CI_RUN")" != completed ]]; then
  log "CI run $CI_ID on $SHA is still running; waiting…"
  gh run watch "$CI_ID" --exit-status >/dev/null || error "CI run $CI_ID on $SHA failed."
else
  CI="$(jq -r .conclusion <<<"$CI_RUN")"
  [[ "$CI" == success ]] || error "CI on $SHA is '$CI', not success."
fi
log "CI on $SHA passed."

run git tag -a "$TAG" -m "$TAG"
RESUME="A local tag $TAG exists but is not pushed. Delete it with \`git tag -d $TAG\` and rerun."
run git push origin "$TAG"

# ── Stage 2: the tag's release run ──
stage 2 "release images" "Tag $TAG is pushed. Fix and rerun its release.yml run (gh run rerun <id>), then pin, commit and push $PROD_FILE by hand and run stage 4: git -C $PROD_DIR pull --ff-only && $MAKE -C $PROD_DIR prod-deploy DOMAIN=$DOMAIN"
if [[ "$DRY_RUN" == 1 ]]; then
  run gh run watch "<release.yml run of $TAG>" --exit-status
else
  RELEASE_ID=""
  for ((waited = 0; waited < RELEASE_TIMEOUT; waited += 5)); do
    RELEASE_ID="$(gh run list --workflow release.yml --branch "$TAG" --event push --commit "$SHA" \
      --json databaseId --jq '.[0].databaseId // empty')"
    if [[ -n "$RELEASE_ID" ]]; then
      break
    fi
    sleep 5
  done
  [[ -n "$RELEASE_ID" ]] || error "no release.yml run for $TAG appeared within ${RELEASE_TIMEOUT}s."
  log "Waiting for release.yml run $RELEASE_ID of $TAG…"
  gh run watch "$RELEASE_ID" --exit-status >/dev/null || error "release.yml run $RELEASE_ID of $TAG failed."
  log "The $TAG images are built."
fi

# ── Stage 3: pin the tag ──
stage 3 "pin" "The $TAG images exist. Set the three app image tags in $PROD_FILE to $TAG, commit only that file as 'chore(release): pin $TAG', push main, then run stage 4: git -C $PROD_DIR pull --ff-only && $MAKE -C $PROD_DIR prod-deploy DOMAIN=$DOMAIN"
PINNED="$(mktemp)"
trap 'rm -f "$PINNED"' EXIT
sed -E "s#(ghcr\\.io/nicograef/what-the-flag-(migrate|backend|edge)):v[0-9]+\\.[0-9]+\\.[0-9]+#\\1:$TAG#" "$PROD_FILE" > "$PINNED"
[[ "$(grep -cE "what-the-flag-(migrate|backend|edge):$TAG" "$PINNED")" == 3 ]] || error "pinning did not set three image tags to $TAG."
if [[ "$DRY_RUN" == 1 ]]; then
  diff -u "$PROD_FILE" "$PINNED" || true
else
  cat "$PINNED" > "$PROD_FILE"
fi
run git commit --quiet -m "chore(release): pin $TAG" -- "$PROD_FILE"
PIN_SHA="$(git rev-parse HEAD)"
RESUME="A local commit pins $TAG but is not pushed. Run \`git pull --rebase\` and \`git push origin main\`, then stage 4: git -C $PROD_DIR pull --ff-only && $MAKE -C $PROD_DIR prod-deploy DOMAIN=$DOMAIN"
run git push origin main

# ── Stage 4: deploy ──
stage 4 "deploy" "main pins $TAG. Run by hand: git -C $PROD_DIR pull --ff-only && $MAKE -C $PROD_DIR prod-deploy DOMAIN=$DOMAIN"
run git -C "$PROD_DIR" pull --ff-only
if [[ "$DRY_RUN" != 1 ]]; then
  PULLED="$(git -C "$PROD_DIR" rev-parse HEAD)"
  [[ "$PULLED" == "$PIN_SHA" ]] || error "$PROD_DIR is at $PULLED after the pull, not the pin commit $PIN_SHA."
fi
run "$MAKE" -C "$PROD_DIR" prod-deploy DOMAIN="$DOMAIN"

# ── Stage 5: health ──
stage 5 "health" "The deploy ran. Check: docker compose -f $PROD_DIR/$PROD_FILE logs backend"
for ((i = 1; i <= HEALTH_TRIES; i++)); do
  if curl -fsS --max-time 5 "https://$DOMAIN/api/health" | jq -e '.status == "ok"' >/dev/null 2>&1; then
    break
  fi
  if [[ $i -eq $HEALTH_TRIES ]]; then
    error "https://$DOMAIN/api/health did not answer ok."
  fi
  sleep 3
done
log "https://$DOMAIN/api/health answers ok."
log "Running images:"
(cd "$PROD_DIR" && docker compose -f "$PROD_FILE" ps --format '  {{.Service}}  {{.Image}}')
if [[ "$DRY_RUN" != 1 ]]; then
  BACKEND_IMAGE="$(cd "$PROD_DIR" && docker compose -f "$PROD_FILE" ps --format '{{.Image}}' backend)"
  [[ "$BACKEND_IMAGE" == *":$TAG" ]] || error "the backend runs '$BACKEND_IMAGE', not $TAG."
fi

echo ""
if [[ "$DRY_RUN" == 1 ]]; then
  log "Dry run of $TAG complete; nothing was changed."
else
  log "Shipped $TAG — https://$DOMAIN"
fi
