#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"
if ! xcodebuild -version >/dev/null 2>&1; then
  for app in "/Applications/Xcode.app" "$HOME/Downloads/app/xcode/Xcode.app"; do
    if [[ -x "$app/Contents/Developer/usr/bin/xcodebuild" ]]; then
      export DEVELOPER_DIR="$app/Contents/Developer"
      break
    fi
  done
fi
xcodebuild \
  -project ios_app/fetal_movement/fetal_movement.xcodeproj \
  -scheme fetal_movement \
  -destination 'generic/platform=iOS Simulator' \
  -quiet \
  CODE_SIGNING_ALLOWED=NO \
  build
