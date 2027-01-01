#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
sdk=${ANDROID_HOME:-${ANDROID_SDK_ROOT:-}}
tools=${BUILD_TOOLS:-$sdk/build-tools/35.0.0}
platform=${ANDROID_JAR:-$sdk/platforms/android-35/android.jar}
version=${1:-dev}
[[ "$version" =~ ^[a-zA-Z0-9.-]+$ ]] || exit 2
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
mkdir -p "$work"/{res/drawable-nodpi,assets,classes,dex} dist
cp dash/192.png "$work/assets/"
cp dash/512.png "$work/res/drawable-nodpi/launcher.png"
sed '/<link rel="manifest"/d' dash/index.html > "$work/assets/index.html"
"$tools/aapt2" compile --dir "$work/res" -o "$work/res.zip"
"$tools/aapt2" link -I "$platform" --manifest android/AndroidManifest.xml \
 --version-name "$version" --version-code "$(date +%s)" \
 -A "$work/assets" -o "$work/app.apk" "$work/res.zip"
if [[ -n "${ECJ_JAR:-}" ]]; then
 java -jar "$ECJ_JAR" -1.8 -proc:none -bootclasspath "$platform:$tools/core-lambda-stubs.jar" -d "$work/classes" android/src/*.java
else
 javac -source 8 -target 8 -bootclasspath "$platform:$tools/core-lambda-stubs.jar" -d "$work/classes" android/src/*.java
fi
"$tools/d8" --lib "$platform" --min-api 26 --output "$work/dex" "$work"/classes/com/nasticmc/apexhunter/*.class
zip -qj "$work/app.apk" "$work/dex/classes.dex"
"$tools/zipalign" -f 4 "$work/app.apk" "$work/aligned.apk"
if [[ -n "${AH_KEYSTORE_BASE64:-}" ]]; then
 printf %s "$AH_KEYSTORE_BASE64" | base64 -d > "$work/sign.p12"
 : "${AH_KEYSTORE_PASSWORD:?Signing password required}"
else
 echo '::warning::Temporary signing key. Uninstall earlier builds before installing this APK.'
 export AH_KEYSTORE_PASSWORD="$(openssl rand -hex 24)"
 keytool -genkeypair -keystore "$work/sign.p12" -storetype PKCS12 -alias dash \
  -keyalg RSA -keysize 3072 -validity 10000 -dname 'CN=Apex Hunter Test Build' \
  -storepass:env AH_KEYSTORE_PASSWORD
fi
out=dist/Apex-Hunter-Dash.apk
"$tools/apksigner" sign --ks "$work/sign.p12" --ks-pass env:AH_KEYSTORE_PASSWORD --out "$out" "$work/aligned.apk"
"$tools/apksigner" verify --verbose --print-certs "$out"
"$tools/zipalign" -c 4 "$out"
