#!/bin/sh
# Đóng gói HinatechMusic.exe (cần Go). Chạy từ bất kỳ đâu: sh windows/build.sh
set -e
cd "$(dirname "$0")"
cp ../index.html index.html
go run github.com/tc-hib/go-winres@v0.3.3 make --arch amd64
mkdir -p ../dist
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-H windowsgui" -o ../dist/HinatechMusic.exe .
ls -l ../dist/HinatechMusic.exe
