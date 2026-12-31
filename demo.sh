#!/bin/sh
set -eu
cd "$(dirname "$0")"
export GOMAXPROCS=${GOMAXPROCS:-2}
mkdir -p dist docs
go build -trimpath -buildvcs=false -p 2 -o dist/preview ./cmd/miustep
dist/preview -preview docs/poses.png
dist/preview -demo | ffmpeg -filter_threads 2 -threads 2 -hide_banner -loglevel error -f rawvideo -pix_fmt rgba -s 960x480 -r 60 -i - -an -c:v libx264 -threads 2 -preset veryfast -pix_fmt yuv420p -movflags +faststart -y dist/MiuStep.mp4
test "$(ffprobe -v error -show_entries stream=nb_frames -of csv=p=0 dist/MiuStep.mp4)" = 840

dist/preview -follow-demo golden | ffmpeg -filter_threads 2 -threads 2 -hide_banner -loglevel error -f rawvideo -pix_fmt rgba -s 960x480 -r 60 -i - -an -c:v libx264 -threads 2 -preset veryfast -pix_fmt yuv420p -movflags +faststart -y dist/MiuStep-Golden.mp4
test "$(ffprobe -v error -show_entries stream=nb_frames -of csv=p=0 dist/MiuStep-Golden.mp4)" = 780

dist/preview -speed-demo | ffmpeg -filter_threads 2 -threads 2 -hide_banner -loglevel error -f rawvideo -pix_fmt rgba -s 960x480 -r 60 -i - -an -c:v libx264 -threads 2 -preset veryfast -crf 15 -pix_fmt yuv420p -movflags +faststart -y dist/MiuStep-speed.mp4
test "$(ffprobe -v error -show_entries stream=nb_frames -of csv=p=0 dist/MiuStep-speed.mp4)" = 720

dist/preview -roll-demo | ffmpeg -filter_threads 2 -threads 2 -hide_banner -loglevel error -f rawvideo -pix_fmt rgba -s 1280x320 -r 60 -i - -an -c:v libx264 -threads 2 -preset veryfast -crf 15 -pix_fmt yuv420p -movflags +faststart -y dist/MiuStep-roll.mp4
test "$(ffprobe -v error -show_entries stream=nb_frames -of csv=p=0 dist/MiuStep-roll.mp4)" = 600
