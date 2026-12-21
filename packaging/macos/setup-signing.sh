#!/bin/bash
# Sets up Developer ID signing and notarization of si Studio for the release
# workflow (DST-1), one question at a time. Run it in Terminal (not through an
# agent): it asks for passwords and never prints them.
#
#   ./packaging/macos/setup-signing.sh
#
# It stores four GitHub secrets on felipeg48/simple-ideas:
#   MACOS_CERT_P12       your exported Developer ID certificate (Certificates.p12)
#   MACOS_CERT_PASSWORD  the password you gave it when you exported it
#   NOTARY_APPLE_ID      your Apple ID email
#   NOTARY_PASSWORD      an app-specific password for notarization
# and a local notarytool profile "si-notary" (SI_NOTARY_PROFILE=si-notary make desktop-mac).
set -euo pipefail

REPO=felipeg48/simple-ideas
TEAM=A9W7T2WUBT
bold() { printf '\n\033[1m%s\033[0m\n' "$1"; }
ask_secret() { # prompt, variable: reads without echo
	local v
	IFS= read -r -s -p "$1" v
	echo
	printf -v "$2" '%s' "$v"
}

command -v gh >/dev/null || { echo "This needs the GitHub CLI: brew install gh"; exit 1; }
gh auth status >/dev/null 2>&1 || { echo "Log in to GitHub first: gh auth login"; exit 1; }

bold "Step 1 of 3 · your certificate"
default="$HOME/Desktop/Certificates.p12"
read -r -p "Where is the exported certificate? [$default] " p12
p12=${p12:-$default}
p12=${p12/#\~/$HOME}
[ -f "$p12" ] || { echo "No file at $p12. Export it from Keychain Access (My Certificates → Developer ID Application → Export) and run this again."; exit 1; }
for try in 1 2 3; do
	ask_secret "The password you chose when you exported it: " certpw
	if subj=$(P12PW="$certpw" /usr/bin/openssl pkcs12 -in "$p12" -nokeys -passin env:P12PW 2>/dev/null | grep -m1 subject); then
		break
	fi
	echo "That password does not open the file. Try again."
	[ "$try" = 3 ] && exit 1
done
case "$subj" in
	*"Developer ID Application"*) echo "OK: $(echo "$subj" | sed 's/.*CN *= *//; s/,.*//')" ;;
	*) echo "This file holds no Developer ID Application certificate ($subj)."; exit 1 ;;
esac
if ! P12PW="$certpw" /usr/bin/openssl pkcs12 -in "$p12" -nocerts -nodes -passin env:P12PW 2>/dev/null | grep -q "PRIVATE KEY"; then
	echo "The file has the certificate but not its private key. In Keychain Access, open the certificate's row (the ▸) and export the row itself, then run this again."
	exit 1
fi
base64 -i "$p12" | gh secret set MACOS_CERT_P12 --repo "$REPO" >/dev/null
printf '%s' "$certpw" | gh secret set MACOS_CERT_PASSWORD --repo "$REPO" >/dev/null
echo "Stored MACOS_CERT_P12 and MACOS_CERT_PASSWORD on GitHub."

bold "Step 2 of 3 · a password for notarization"
cat <<'TXT'
Apple wants a separate "app-specific password" for this. Your browser opens
account.apple.com now. There:
  1. Sign in.
  2. Sign-In and Security → App-Specific Passwords → the + button.
  3. Name it "si notary" and press Create.
  4. Copy the password it shows (four groups of letters, like abcd-efgh-ijkl-mnop).
TXT
read -r -p "Press Return to open the page… " _
open "https://account.apple.com/account/manage"
read -r -p "Your Apple ID email (the one you signed in with): " appleid
for try in 1 2 3; do
	ask_secret "The app-specific password (paste it): " apppw
	echo "Checking with Apple…"
	if xcrun notarytool history --apple-id "$appleid" --password "$apppw" --team-id "$TEAM" >/dev/null 2>&1; then
		echo "OK: Apple accepts it."
		break
	fi
	echo "Apple refused that email and password (check both; the password is the new app-specific one, not your Apple ID password)."
	[ "$try" = 3 ] && exit 1
done

bold "Step 3 of 3 · storing it"
printf '%s' "$appleid" | gh secret set NOTARY_APPLE_ID --repo "$REPO" >/dev/null
printf '%s' "$apppw" | gh secret set NOTARY_PASSWORD --repo "$REPO" >/dev/null
echo "Stored NOTARY_APPLE_ID and NOTARY_PASSWORD on GitHub."
xcrun notarytool store-credentials si-notary --apple-id "$appleid" --password "$apppw" --team-id "$TEAM" >/dev/null
echo "Stored the local notary profile si-notary (for SI_NOTARY_PROFILE=si-notary make desktop-mac)."

echo
gh secret list --repo "$REPO" | grep -E 'MACOS_CERT|NOTARY' || true
read -r -p "Delete $p12 now that it is stored? [Y/n] " del
case "${del:-y}" in [Yy]*) rm -f "$p12"; echo "Deleted." ;; esac
bold "Done. The next release signs and notarizes si Studio."
