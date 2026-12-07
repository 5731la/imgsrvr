#!/bin/sh
set -eu

go build -o /tmp/imgsrvr .
exec /tmp/imgsrvr
