#!/bin/bash

wsm="./mimetypes2jsons.wasm"

path2types="/etc/apache2/mime.types"

repo='apache/httpd'
path='refs/heads/trunk/docs/conf/mime.types'
url="https://raw.githubusercontent.com/${repo}/${path}"

input1() {
	echo '#ignore me'
	echo 'application/xml   xml   xsl'
	echo 'text/javascript   js    mjs'
	echo 'text/javascript   js    mjs # i am comment'
	echo 'text/javascript   js    mjs #metoo'
}

input2() {
	cat "${path2types}"
}

input3net() {
	curl --silent --show-error --fail --location "${url}"
}

run_wasi() {
	cat /dev/stdin |
		wasmtime run "${wsm}"
}

echo parsing example types
input1 | run_wasi | jq -c
echo

test -f "${path2types}" || exec env pat="${path2types}" sh -c '
	echo mime.types file "${pat}" missing.
	exit 1
'

echo parsing $path2types
input2 | run_wasi | tail | jq -c
echo

#echo parsing $url
#input3net | run_wasi | tail | jq -c
#echo
