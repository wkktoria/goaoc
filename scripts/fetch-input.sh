#!/usr/bin/env bash

set -euo pipefail

if [[ $# -ne 3 ]]; then
    echo "Usage: $0 <year> <day> <session>"
    exit 1
fi

year="$1"
day="$2"
session="$3"

if ! [[ "$year" =~ ^[0-9]{4}$ ]] || ! [[ "$day" =~ ^[0-9]{1,2}$ ]]; then
    echo "Invalid year or day"
    exit 1
fi

day_num=$((10#$day))

if (( day_num < 1 || day_num > 25 )); then
    echo "Day must be between 1 and 25"
    exit 1
fi

printf -v day "%02d" "$day_num"

dir="${year}/day${day}"
input_file="${dir}/input.txt"
url="https://adventofcode.com/${year}/day/${day_num}/input"

if [[ ! -d "$dir" ]]; then
    echo "Directory does not exist: $dir"
    echo "Run the setup script first."
    exit 1
fi

if [[ -s "$input_file" ]]; then
    echo "Input already exists: $input_file"
    exit 1
fi

if [[ -z "$session" ]]; then
    echo "Session token cannot be empty"
    exit 1
fi

echo "Downloading input for ${year}/day${day}..."

curl \
    --fail \
    --silent \
    --show-error \
    --cookie "session=${session}" \
    --output "$input_file" \
    "$url"

echo "Downloaded input to $input_file"
