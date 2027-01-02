#!/bin/sh
# Đóng gói HinatechMusic.apk. Cần Java 17+, Android SDK (ANDROID_HOME) có platforms;android-35 và build-tools;35.0.0.
# Khóa ký để ngoài kho mã: LOAXIN_KEY=đường dẫn .jks, LOAXIN_PASS=mật khẩu. Mất khóa thì bản mới không cài đè lên bản cũ được.
set -e
cd "$(dirname "$0")"
: "${ANDROID_HOME:?chưa đặt ANDROID_HOME}" "${LOAXIN_KEY:?chưa đặt LOAXIN_KEY}" "${LOAXIN_PASS:?chưa đặt LOAXIN_PASS}"
T="$ANDROID_HOME/build-tools/35.0.0"; J="$ANDROID_HOME/platforms/android-35/android.jar"; O=$(mktemp -d); trap 'rm -rf "$O"' EXIT
mkdir -p "$O/assets" "$O/gen" "$O/cls" "$O/dex" ../dist
cp ../index.html "$O/assets/"
"$T/aapt2" compile --dir res -o "$O/res.zip"
"$T/aapt2" link -o "$O/a.apk" -I "$J" --manifest AndroidManifest.xml --java "$O/gen" -A "$O/assets" --min-sdk-version 28 --target-sdk-version 34 --version-code 340 --version-name 3.4 "$O/res.zip"
javac -Xlint:all,-serial,-deprecation,-options -source 17 -target 17 -encoding UTF-8 -classpath "$J" -d "$O/cls" $(find java "$O/gen" -name '*.java')
"$T/d8" --release --min-api 28 --lib "$J" --output "$O/dex" $(find "$O/cls" -name '*.class')
(cd "$O/dex" && zip -q ../a.apk classes.dex)
"$T/zipalign" -f 4 "$O/a.apk" "$O/b.apk"
"$T/apksigner" sign --ks "$LOAXIN_KEY" --ks-pass env:LOAXIN_PASS --out ../dist/HinatechMusic.apk "$O/b.apk"
rm -f ../dist/HinatechMusic.apk.idsig
"$T/apksigner" verify --min-sdk-version 28 ../dist/HinatechMusic.apk
ls -l ../dist/HinatechMusic.apk
