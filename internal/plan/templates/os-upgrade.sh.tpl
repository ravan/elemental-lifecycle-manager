set -e

HOST="${HOST:-/host}"
DEPLOYMENT="${DEPLOYMENT:-$HOST/etc/elemental/deployment.yaml}"
OS_IMAGE_REPO="{{ .OSImageRepo }}"
OS_VERSION="{{ .OSImageVersion }}"
INCOMING="$OS_IMAGE_REPO:$OS_VERSION"
TARGET_REFS="{{ range .AcceptedTargetRefs }}
{{ . }}{{ end }}"
CURRENT_REFS=$(sed -n 's/^[[:space:]]*uri:[[:space:]]*//p' "$DEPLOYMENT" 2>/dev/null || true)

# On fresh systems, we have a sourceOS specified with raw (e.g. raw://../squashfs.img) data
# instead of from an OCI image, so for instances that CURRENT_REFS is empty we
# assume that this is a fresh system and proceed with the upgrade.
if [ -n "$CURRENT_REFS" ]; then
    for CURRENT in $CURRENT_REFS; do
        for TARGET in $TARGET_REFS; do
            if [ "$CURRENT" = "$TARGET" ]; then
                echo "Active OS image is already at correct version $OS_VERSION. Upgrade has been performed."
                exit 0
            fi
        done
    done
fi

{{ if .FetchRemote }}USE_LOCAL_IMAGES=false {{ end }}upgrader "$INCOMING" && chroot /host reboot
