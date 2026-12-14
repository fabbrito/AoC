#!/usr/bin/env bash
#
# Scaffold a day's solution from <lang>/templates, and its shared input file
# inputs/<year>/dayNN.txt. Existing files are left alone.
#
# usage: scripts/new-day.sh <rust|python|go> <year> <day>

root=${BASH_SOURCE[0]%/*}/..

lang=$1
year=$2
day=$3

if [[ -z $lang || -z $year || -z $day ]]; then
	echo "usage: ${0##*/} <rust|python|go> <year> <day>" >&2
	exit 1
fi

if [[ ! $day =~ ^[0-9]+$ ]] || ((10#$day < 1 || 10#$day > 25)); then
	echo 'day must be 1-25' >&2
	exit 1
fi

n=$((10#$day))
printf -v padded '%02d' "$n"

# scaffold <template> <dest>: fill the day's number in.
scaffold() {
	local template dest=$2
	if [[ -e $dest ]]; then
		echo "exists: $dest"
		return
	fi
	template=$(<"$1") || exit 1
	template=${template//dayNN/day$padded}
	template=${template//DayNN/Day$padded}
	mkdir -p "${dest%/*}" || exit 1
	echo "${template//DAYNUM/$n}" >"$dest" || exit 1
	echo "created: $dest"
}

templates=$root/$lang/templates

case $lang in
	rust)
		if [[ ! -d $root/rust/$year ]]; then
			echo "no crate for $year - add it to rust/Cargo.toml first" >&2
			exit 1
		fi
		scaffold "$templates/day.rs" "$root/rust/$year/src/bin/day$padded.rs"
		;;
	python)
		pkg=$root/python/y$year
		mkdir -p "$pkg" && : >>"$pkg/__init__.py" || exit 1
		scaffold "$templates/day.py.tmpl" "$pkg/day$padded.py"
		scaffold "$templates/test_day.py.tmpl" "$pkg/test_day$padded.py"
		;;
	go)
		dir=$root/go/$year/day$padded
		scaffold "$templates/main.go.tmpl" "$dir/main.go"
		scaffold "$templates/main_test.go.tmpl" "$dir/main_test.go"
		;;
	*)
		echo "unknown language: $lang" >&2
		exit 1
		;;
esac

input=$root/inputs/$year/day$padded.txt

if [[ ! -e $input ]]; then
	mkdir -p "${input%/*}" || exit 1
	: >"$input" || exit 1
	echo "created: $input"
fi

echo "run: make run L=$lang YEAR=$year DAY=$n"
