#!/bin/sh
# Builds "si Studio.app" (universal: Apple silicon + Intel) into desktop/dist and
# zips it. The app holds the si binary and the native shell. Prefer the
# project's Developer ID when its private key is available; a local build
# falls back to the self-signed identity or an ad-hoc signature.
set -eu
cd "$(dirname "$0")"
VERSION=$(sed -n 's/^const version = "\(.*\)"$/\1/p' ../cmd/si/main.go)
APP="dist/si Studio.app"
rm -rf dist
mkdir -p "$APP/Contents/MacOS" "$APP/Contents/Resources"
export MACOSX_DEPLOYMENT_TARGET=13.0
for arch in arm64 amd64; do
	carch=$arch; [ "$arch" = amd64 ] && carch=x86_64
	(cd .. && CGO_ENABLED=0 GOOS=darwin GOARCH=$arch go build -trimpath -ldflags "-s -w" -o "desktop/dist/si-$arch" ./cmd/si)
	CGO_ENABLED=1 GOOS=darwin GOARCH=$arch CC="clang -arch $carch" go build -trimpath -ldflags "-s -w" -o "dist/shell-$arch" .
done
lipo -create dist/si-arm64 dist/si-amd64 -output "$APP/Contents/MacOS/si"
lipo -create dist/shell-arm64 dist/shell-amd64 -output "$APP/Contents/MacOS/si-studio"
rm dist/si-arm64 dist/si-amd64 dist/shell-arm64 dist/shell-amd64
sed "s/__VERSION__/$VERSION/g" Info.plist > "$APP/Contents/Info.plist"
cp AppIcon.icns "$APP/Contents/Resources/"
DEVELOPER_ID='Developer ID Application: Felipe Gutierrez Cruz (A9W7T2WUBT)'
if [ "${SI_SIGN_IDENTITY+x}" ]; then
	IDENTITY=$SI_SIGN_IDENTITY
elif security find-identity -v -p codesigning | grep -F '"'"$DEVELOPER_ID"'"' >/dev/null; then
	IDENTITY=$DEVELOPER_ID
else
	IDENTITY='simple-ideas Self-Signed'
fi
if security find-identity -v -p codesigning | grep -F '"'"$IDENTITY"'"' >/dev/null; then
	case "$IDENTITY" in
		'Developer ID Application:'*)
			for binary in "$APP/Contents/MacOS/si" "$APP/Contents/MacOS/si-studio"; do
				codesign --force --options runtime --timestamp --sign "$IDENTITY" "$binary"
			done
			codesign --force --options runtime --timestamp --sign "$IDENTITY" "$APP"
			;;
		*) codesign --force --deep --sign "$IDENTITY" "$APP" ;;
	esac
else
	if [ "${SI_SIGN_IDENTITY+x}" ]; then echo "signing identity not available: $IDENTITY" >&2; exit 1; fi
	codesign --force --deep --sign - "$APP"
fi
codesign --verify --deep --strict "$APP"
(cd dist && ditto -c -k --keepParent "si Studio.app" "si-Studio-$VERSION-macos.zip")
if [ -n "${SI_NOTARY_PROFILE:-}" ]; then
	case "$IDENTITY" in 'Developer ID Application:'*) ;; *) echo 'notarization requires Developer ID signing' >&2; exit 1;; esac
	# SI_NOTARY_KEYCHAIN: the keychain holding the profile (the release runner's own)
	xcrun notarytool submit "dist/si-Studio-$VERSION-macos.zip" --keychain-profile "$SI_NOTARY_PROFILE" ${SI_NOTARY_KEYCHAIN:+--keychain "$SI_NOTARY_KEYCHAIN"} --wait
	xcrun stapler staple "$APP"
	xcrun stapler validate "$APP"
	(cd dist && ditto -c -k --keepParent "si Studio.app" "si-Studio-$VERSION-macos.zip")
fi
echo "built desktop/dist/si Studio.app and desktop/dist/si-Studio-$VERSION-macos.zip"
