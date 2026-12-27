#!/bin/sh
# CLI smoke test. Usage: tools/smoke.sh [path/to/units] (default: ./build/units)
set -eu
units=${1:-./build/units}

check() {
	want=$1
	shift
	got=$("$units" "$@") || true
	if [ "$got" != "$want" ]; then
		echo "units $*: got '$got', want '$want'" >&2
		exit 1
	fi
}

check_exit() {
	want=$1
	shift
	set +e
	"$units" "$@" >/dev/null 2>&1
	got=$?
	set -e
	if [ "$got" != "$want" ]; then
		echo "units $*: exit $got, want $want" >&2
		exit 1
	fi
}

check "6.213712 mi" convert 10 km mi
check "37 °C" convert 98.6 F C
check "4.54609 L" convert 1 imp-gal l
check "3.785412 L" convert 1 us-gal l
check "1.5 GiB" convert 1536 MiB GiB
check "1.5 GiB" convert 1536 MiB
check "3.281 ft" convert 1 m ft --decimals 3
check '{"value":"10","from":"km","to":"mi","dimension":"length","result":6.213712,"text":"6.213712 mi","exact":"78125/12573"}' convert 10 km mi --json
check '{"error":{"code":"dimension_mismatch","message":"cannot convert kg (mass) to m (length)"}}' convert 1 kg m --json
check "units 0.1.0" --version
"$units" list length
"$units" convert -40 C F --json | python3 -m json.tool
"$units" list --json | python3 -m json.tool >/dev/null
"$units" --help >/dev/null
check_exit 1 convert 1 kg m
check_exit 1 convert abc m km
check_exit 1 convert 1 gal l
check_exit 2 convert 1
check_exit 2 frobnicate
if [ "$("$units" convert 1 kg m 2>&1)" != "units: cannot convert kg (mass) to m (length)" ]; then
	echo "unexpected dimension mismatch message" >&2
	exit 1
fi
echo "smoke test passed"
