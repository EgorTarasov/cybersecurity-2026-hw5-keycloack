#!/bin/bash
set -e

exec 3<>/dev/tcp/localhost/9000

printf 'GET /health/ready HTTP/1.1\r\n' >&3
printf 'Host: localhost\r\n' >&3
printf 'Connection: close\r\n' >&3
printf '\r\n' >&3

grep -q '"UP"' <&3
