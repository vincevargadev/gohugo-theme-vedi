#!/bin/bash

# Release script for the vedi example site (vedi.vincevarga.dev)
#
# This script deploys the Hugo theme showcase from exampleSite to the shared
# server that also hosts the other vincevarga.dev sites.
#
# Required configuration (set in the environment or in an untracked
# .release.env file next to this script):
#   DEPLOY_SSH_KEY   Path to the SSH private key
#   DEPLOY_SSH_HOST  SSH destination (user@host)
#
# Optional configuration:
#   DEPLOY_DOMAIN       Site domain (default: vedi.vincevarga.dev)
#   DEPLOY_GITHUB_REPO  GitHub repo for deployment releases
#                       (default: vincevargadev/gohugo-theme-vedi)
#
# Server requirements:
#   - Caddy installed and running as a systemd service
#   - SSH access with the configured key
#
# Server structure (created automatically if missing):
#   /etc/caddy/Caddyfile              - Main config: imports all snippets from conf.d
#   /etc/caddy/conf.d/*.caddy         - Individual site configurations
#   /var/www/{domain}/                - Web root for each site
#
# Usage:
#   ./release.sh           - Normal release
#   ./release.sh --debug   - Release with additional health checks
#   ./release.sh --help    - Show help
#
# Preconditions checked before deploying:
#   - current branch is main
#   - working tree is clean
#   - local main matches origin/main
#   - exampleSite uses the local theme checkout (not a published override)
#
# After a successful deploy, a timestamped GitHub release records the deployed
# commit. If release creation fails, the script prints a warning and the
# deployment is left untouched.

# Stop execution on any failure
set -eo pipefail

# Parse command line arguments
DEBUG_MODE=false
for arg in "$@"; do
    case $arg in
        --debug)
            DEBUG_MODE=true
            shift
            ;;
        --help|-h)
            echo "Usage: $0 [--debug] [--help]"
            echo ""
            echo "Options:"
            echo "  --debug    Enable debug mode with additional health checks"
            echo "  --help     Show this help message"
            echo ""
            echo "Required environment variables (or values in untracked .release.env):"
            echo "  DEPLOY_SSH_KEY   Path to the SSH private key"
            echo "  DEPLOY_SSH_HOST  SSH destination (user@host)"
            echo ""
            echo "Optional environment variables:"
            echo "  DEPLOY_DOMAIN       Site domain (default: vedi.vincevarga.dev)"
            echo "  DEPLOY_GITHUB_REPO  GitHub repo for deployment releases"
            echo ""
            exit 0
            ;;
        *)
            echo "Unknown option: $arg"
            echo "Use --help for usage information"
            exit 1
            ;;
    esac
done

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$SCRIPT_DIR"

# Load untracked local deployment settings if present. This keeps server
# addresses and SSH key paths out of the public repository.
if [ -f "$SCRIPT_DIR/.release.env" ]; then
    set -a
    # shellcheck disable=SC1091
    . "$SCRIPT_DIR/.release.env"
    set +a
fi

SSH_KEY="${DEPLOY_SSH_KEY:-}"
SSH_HOST="${DEPLOY_SSH_HOST:-}"
SSH_KEY="${SSH_KEY/#\~/$HOME}"

if [ -z "$SSH_KEY" ] || [ -z "$SSH_HOST" ]; then
    echo "❌ Missing deployment configuration." >&2
    echo "   Set DEPLOY_SSH_KEY and DEPLOY_SSH_HOST in the environment or in an untracked .release.env file." >&2
    echo "   Run ./release.sh --help for details." >&2
    exit 1
fi

if [ ! -f "$SSH_KEY" ]; then
    echo "❌ SSH key not found at the configured DEPLOY_SSH_KEY path." >&2
    exit 1
fi

# Project configuration
# The domain is used for both the Caddy snippet filename and the web root directory
DOMAIN="${DEPLOY_DOMAIN:-vedi.vincevarga.dev}"
CADDY_SNIPPET="${DOMAIN}.caddy"
GITHUB_REPO="${DEPLOY_GITHUB_REPO:-vincevargadev/gohugo-theme-vedi}"
THEME_MODULE="github.com/vincevargadev/gohugo-theme-vedi"
EXAMPLE_SITE_DIR="$SCRIPT_DIR/exampleSite"
PUBLIC_DIR="$EXAMPLE_SITE_DIR/public"

# Server paths
SERVER_WEB_ROOT="/var/www/$DOMAIN"
CADDY_CONF_DIR="/etc/caddy/conf.d"
CADDY_MAIN_CONFIG="/etc/caddy/Caddyfile"

ssh_remote() {
    ssh -i "$SSH_KEY" "$SSH_HOST" "$@"
}

#==============================================================================
# PREFLIGHT CHECKS
#==============================================================================

echo "🟡 Running deploy preflight checks..."

# The deployed commit must be on main, clean, and pushed so the GitHub release
# can point to a commit that exists on the remote.
CURRENT_BRANCH=$(git symbolic-ref --short HEAD 2>/dev/null || true)
if [ "$CURRENT_BRANCH" != "main" ]; then
    echo "❌ Deployment must run from the main branch (current: ${CURRENT_BRANCH:-detached HEAD})." >&2
    exit 1
fi

if [ -n "$(git status --porcelain)" ]; then
    echo "❌ Working tree is not clean. Commit, stash, or remove these changes before deploying:" >&2
    git status --short >&2
    exit 1
fi

REMOTE_SHA=$(git ls-remote origin refs/heads/main 2>/dev/null | awk 'NR==1 {print $1}') || {
    echo "❌ Could not reach origin to verify main is pushed. Check network and credentials." >&2
    exit 1
}
DEPLOY_SHA=$(git rev-parse HEAD)
if [ -z "$REMOTE_SHA" ] || [ "$DEPLOY_SHA" != "$REMOTE_SHA" ]; then
    echo "❌ Local main ($DEPLOY_SHA) is not in sync with origin/main (${REMOTE_SHA:-unknown})." >&2
    echo "   Push or pull/rebase first so the deployed commit exists on GitHub." >&2
    exit 1
fi

if [ ! -f "$EXAMPLE_SITE_DIR/hugo.toml" ] || [ ! -f "$CADDY_SNIPPET" ]; then
    echo "❌ Missing exampleSite configuration or Caddy snippet ($CADDY_SNIPPET)." >&2
    exit 1
fi

# The showcase is built from this checkout, so exampleSite's go.mod must keep
# pointing at the local theme directory.
LOCAL_THEME_REPLACE=$(cd "$EXAMPLE_SITE_DIR" && go mod edit -json | python3 -c '
import json
import sys

theme = "github.com/vincevargadev/gohugo-theme-vedi"
data = json.load(sys.stdin)
for replacement in data.get("Replace") or []:
    old = replacement.get("Old") or {}
    if old.get("Path") == theme:
        print(replacement.get("New", {}).get("Path", ""))
        sys.exit(0)
print("")
')
if [ "$LOCAL_THEME_REPLACE" != "../" ]; then
    echo "❌ exampleSite/go.mod must replace $THEME_MODULE with ../ so the showcase deploys this checkout." >&2
    exit 1
fi

if ! command -v hugo >/dev/null 2>&1; then
    echo "❌ Hugo is not installed or not on PATH." >&2
    exit 1
fi

echo "🟢 Preflight checks passed."

#==============================================================================
# RELEASE PROCESS
#==============================================================================

# Generate timestamp for backup
TIMESTAMP=$(date +"%Y%m%d_%H%M%S")
BACKUP_PATH="${SERVER_WEB_ROOT}.${TIMESTAMP}.bak"

# Start timing the release process
START_TIME=$(date +%s)

echo "Starting release process for $DOMAIN..."

# Build the example site locally. Keep Hugo's generated resource cache in a
# temporary directory so the repository stays clean.
echo "🟡 Building Hugo example site..."
RESOURCE_DIR="$(mktemp -d "${TMPDIR:-/tmp}/vedi-hugo-resources.XXXXXX")"
cleanup_resource_dir() {
    rm -rf "$RESOURCE_DIR"
}
trap cleanup_resource_dir EXIT
HUGO_RESOURCEDIR="$RESOURCE_DIR" HUGO_ENV=production hugo --gc --logLevel info \
    --source="$EXAMPLE_SITE_DIR" --cleanDestinationDir --forceSyncStatic
echo "🟢 Hugo example site built."

if [ ! -f "$PUBLIC_DIR/index.html" ]; then
    echo "❌ Hugo build did not produce $PUBLIC_DIR/index.html." >&2
    exit 1
fi

# Refuse to deploy if the build modified tracked files.
if [ -n "$(git status --porcelain)" ]; then
    echo "❌ Hugo build modified tracked files; refusing to deploy:" >&2
    git status --short >&2
    exit 1
fi

# Debug mode health checks
if [ "$DEBUG_MODE" = true ]; then
    # Verify Caddy is installed on server
    echo "🟡 Verifying Caddy installation on server..."
    ssh_remote "caddy --version"
    echo "🟢 Caddy installation verified."

    # Check current Caddy status
    echo "🟡 Checking current Caddy status..."
    ssh_remote "sudo systemctl status caddy --no-pager"
    echo "🟢 Current Caddy status checked."
fi

#==============================================================================
# SERVER SETUP (Bootstrap if needed)
#==============================================================================
# This section ensures the server has the correct Caddy configuration structure.
# It's safe to run on every deploy - it only creates what's missing.

echo "🟡 Ensuring server Caddy configuration structure..."
ssh_remote "
# Create conf.d directory if it doesn't exist
if [ ! -d '$CADDY_CONF_DIR' ]; then
    echo 'Creating $CADDY_CONF_DIR directory...'
    sudo mkdir -p '$CADDY_CONF_DIR'
fi

# Create or fix main Caddyfile if it doesn't import from conf.d
if [ ! -f '$CADDY_MAIN_CONFIG' ] || ! grep -q 'import.*conf.d' '$CADDY_MAIN_CONFIG'; then
    echo 'Setting up main Caddyfile to import from conf.d...'
    echo 'import $CADDY_CONF_DIR/*.caddy' | sudo tee '$CADDY_MAIN_CONFIG' > /dev/null
    echo 'Main Caddyfile configured.'
else
    echo 'Main Caddyfile already configured correctly.'
fi
"
echo "🟢 Server Caddy configuration structure verified."

#==============================================================================
# DEPLOYMENT
#==============================================================================

# Backup existing deployment
echo "🟡 Backing up existing deployment..."
ssh_remote "if [ -d '$SERVER_WEB_ROOT' ]; then sudo mv '$SERVER_WEB_ROOT' '$BACKUP_PATH' && echo 'Backup created at $BACKUP_PATH'; else echo 'No existing deployment to backup'; fi"
echo "🟢 Existing deployment backed up."

# Copy Caddy snippet to server conf.d
echo "🟡 Copying Caddy snippet to server..."
if [ "$DEBUG_MODE" = true ]; then
    scp -i "$SSH_KEY" "$CADDY_SNIPPET" "$SSH_HOST:$CADDY_CONF_DIR/$CADDY_SNIPPET"
else
    scp -q -i "$SSH_KEY" "$CADDY_SNIPPET" "$SSH_HOST:$CADDY_CONF_DIR/$CADDY_SNIPPET"
fi
echo "🟢 Caddy snippet copied to $CADDY_CONF_DIR/$CADDY_SNIPPET"

# Validate Caddyfile on server (debug mode only)
if [ "$DEBUG_MODE" = true ]; then
    echo "🟡 Validating Caddyfile on server..."
    ssh_remote "caddy validate --config $CADDY_MAIN_CONFIG"
    echo "🟢 Caddyfile validation passed."
fi

# Copy public folder to server
echo "🟡 Copying public folder to server..."
ssh_remote "sudo mkdir -p '$SERVER_WEB_ROOT'"
if [ "$DEBUG_MODE" = true ]; then
    scp -i "$SSH_KEY" -r "$PUBLIC_DIR"/* "$SSH_HOST:$SERVER_WEB_ROOT/"
else
    scp -q -i "$SSH_KEY" -r "$PUBLIC_DIR"/* "$SSH_HOST:$SERVER_WEB_ROOT/"
fi
echo "🟢 Public folder copied to server."

# Reload Caddy service
echo "🟡 Reloading Caddy service..."
ssh_remote "sudo systemctl reload caddy"
echo "🟢 Caddy service reloaded."

# Check Caddy status after reload (debug mode only)
if [ "$DEBUG_MODE" = true ]; then
    echo "🟡 Checking Caddy status after reload..."
    ssh_remote "sudo systemctl status caddy --no-pager"
    echo "🟢 Caddy status checked after reload."
fi

#==============================================================================
# CLEANUP
#==============================================================================

# Clean up old backups (keep only latest 5)
echo "🟡 Cleaning up old backups..."
ssh_remote "
cd /var/www && 
BACKUP_COUNT=\$(ls -1d ${DOMAIN}.*.bak 2>/dev/null | wc -l)
if [ \$BACKUP_COUNT -gt 5 ]; then
    echo \"Found \$BACKUP_COUNT backups, cleaning up...\"
    OLD_BACKUPS=\$(ls -1d ${DOMAIN}.*.bak | sort -r | tail -n +6)
    if [ -n \"\$OLD_BACKUPS\" ]; then
        echo 'Removing old backups:'
        echo \"\$OLD_BACKUPS\"
        echo \"\$OLD_BACKUPS\" | xargs -r sudo rm -rf
        echo 'Old backups removed, kept latest 5'
    fi
else
    echo \"No cleanup needed (\$BACKUP_COUNT backups found, keeping up to 5)\"
fi
"
echo "🟢 Old backups cleaned up."

#==============================================================================
# GITHUB RELEASE
#==============================================================================

create_github_release() {
    local sha="$1"
    local now_utc tag title previous_tag compare_note notes output

    if ! command -v gh >/dev/null 2>&1; then
        echo "gh CLI is not installed or not on PATH." >&2
        return 1
    fi

    now_utc=$(date -u +"%Y-%m-%d %H:%M UTC")
    tag="deploy-$(date -u +%Y%m%d-%H%M%S)-$(git rev-parse --short=7 "$sha")"
    title="Deploy $now_utc"

    previous_tag=$(gh release list --repo "$GITHUB_REPO" --limit 1 --json tagName --jq '.[0].tagName // empty' 2>/dev/null) || previous_tag=""
    if [ -n "$previous_tag" ]; then
        compare_note="Changes since previous deploy: https://github.com/$GITHUB_REPO/compare/$previous_tag...$sha"
    else
        compare_note="This is the first deployment release."
    fi

    notes=$(cat <<EOF
Deployed https://$DOMAIN at $now_utc.

Commit: https://github.com/$GITHUB_REPO/commit/$sha
Commit message: $(git log -1 --format=%s "$sha")
Theme: $THEME_MODULE (exampleSite, built from this commit)
Toolchain: $(hugo version 2>/dev/null | head -n 1)
$(go version 2>/dev/null)

$compare_note
EOF
)

    if ! output=$(gh release create "$tag" \
        --repo "$GITHUB_REPO" \
        --target "$sha" \
        --title "$title" \
        --notes "$notes" 2>&1); then
        echo "$output" >&2
        return 1
    fi

    echo "$output"
    return 0
}

echo "🟡 Creating GitHub release..."
if create_github_release "$DEPLOY_SHA"; then
    echo "🟢 GitHub release created."
else
    echo "" >&2
    echo "⚠️  WARNING: The site was deployed successfully, but the GitHub release could not be created." >&2
    echo "   The live site is unaffected. Deployed commit: $DEPLOY_SHA" >&2
    echo "   Check gh installation and login (gh auth status), then create the release manually if needed." >&2
    echo "" >&2
fi

#==============================================================================
# SUMMARY
#==============================================================================

# Calculate and display total execution time
END_TIME=$(date +%s)
DURATION=$((END_TIME - START_TIME))
MINUTES=$((DURATION / 60))
SECONDS=$((DURATION % 60))

echo ""
echo "🎉 Release completed successfully!"
echo ""
if [ $MINUTES -gt 0 ]; then
    echo "⏱️  Total release time: ${MINUTES}m ${SECONDS}s"
else
    echo "⏱️  Total release time: ${SECONDS}s"
fi
echo ""
echo "Your site is now live at https://$DOMAIN"
echo ""
echo "To open the live website in your browser, run:"
echo "🔗 open https://$DOMAIN"
echo ""

say "Release completed successfully!"
