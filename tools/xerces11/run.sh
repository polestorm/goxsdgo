#!/bin/sh
# Runs the XSD 1.1 comparison with Xerces-J on a host with Java 8 (jjs) and writes docs/results/xerces11/
# (docs/methodology.md, section "XSD 1.1 mode: Xerces-J"). Usage, from the repository root:
#
#   sh tools/xerces11/run.sh <ssh host>
#
# The host needs only a Java 8 runtime (Nashorn); nothing is installed there. Xerces-J is downloaded from the
# Apache archive and checked against its published SHA-512.
set -eu
host=$1
root=$(pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
ver=2.12.2
tgz=Xerces-J-bin.$ver-xml-schema-1.1.tar.gz
url=https://archive.apache.org/dist/xerces/j/binaries/$tgz
curl -sSfL -o "$work/$tgz" "$url"
curl -sSfL -o "$work/$tgz.sha512" "$url.sha512"
want=$(sed 's/.*://' "$work/$tgz.sha512" | tr -d ' \n' | tr 'A-F' 'a-f')
got=$(shasum -a 512 "$work/$tgz" | cut -d' ' -f1)
[ "$want" = "$got" ] || { echo "checksum mismatch for $tgz" >&2; exit 1; }
go -C tools/xerces11 run . -root "$root" -out "$work" cases
ssh "$host" 'rm -rf ~/xerces11 && mkdir -p ~/xerces11/w3c'
COPYFILE_DISABLE=1 tar cf - -C "$root/testdata/w3c" xsdtests schemas | ssh "$host" 'tar xf - -C ~/xerces11/w3c'
COPYFILE_DISABLE=1 tar cf - -C "$work" "$tgz" cases.tsv locations.tsv -C "$root/tools/xerces11" xerces11.js |
	ssh "$host" 'tar xf - -C ~/xerces11'
ssh "$host" 'cd ~/xerces11 && tar xzf '"$tgz"' && J=xerces-2_12_2-xml-schema-1.1 &&
	CP=$J/xercesImpl.jar:$J/xml-apis.jar:$J/org.eclipse.wst.xml.xpath2.processor_1.2.1.jar:$J/cupv10k-runtime.jar:$J/icu4j.jar:$J/serializer.jar:$J/resolver.jar &&
	jjs -J-Xmx8g -cp $CP xerces11.js -- cases.tsv locations.tsv w3c/xsdtests w3c/schemas > xerces.tsv' 
ssh "$host" 'cat ~/xerces11/xerces.tsv' > "$work/xerces.tsv"
go -C tools/xerces11 run . -root "$root" compare "$work/xerces.tsv"
