#!/usr/bin/env bash
#
# Scaffold a day's solution from <lang>/templates, and its shared input file
# inputs/y<year>/dayNN.txt. Existing files are left alone.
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

if [[ ! $year =~ ^20[0-9]{2}$ ]]; then
	echo 'year must be 20xx' >&2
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

# A Rust year is a crate and a workspace member.
new_crate() {
	local workspace manifest
	workspace=$(<"$root/rust/Cargo.toml") || exit 1
	if [[ $workspace != *'members = ['* ]]; then
		echo "cannot add $year to rust/Cargo.toml's members" >&2
		exit 1
	fi
	manifest=$(<"$templates/Cargo.toml.tmpl") || exit 1
	mkdir -p "$root/rust/y$year/src/bin" || exit 1
	echo "${manifest//YEARNUM/$year}" >"$root/rust/y$year/Cargo.toml" || exit 1
	echo "${workspace/'members = ['/"members = [\"y$year\", "}" >"$root/rust/Cargo.toml" || exit 1
	echo "created: crate aoc$year"
}

# The gate wants the members sorted and the lock naming every one. Both are
# no-ops on a settled workspace, so they run each time: a rerun heals.
settle_workspace() {
	(cd "$root" && dprint fmt rust/Cargo.toml) || exit 1
	(cd "$root/rust" && cargo metadata --format-version 1 >/dev/null) || exit 1
}

case $lang in
	rust)
		[[ -d $root/rust/y$year ]] || new_crate
		scaffold "$templates/day.rs" "$root/rust/y$year/src/bin/day$padded.rs"
		settle_workspace
		;;
	python)
		pkg=$root/python/y$year
		mkdir -p "$pkg" && : >>"$pkg/__init__.py" || exit 1
		scaffold "$templates/day.py.tmpl" "$pkg/day$padded.py"
		scaffold "$templates/test_day.py.tmpl" "$pkg/test_day$padded.py"
		;;
	go)
		dir=$root/go/y$year/day$padded
		scaffold "$templates/main.go.tmpl" "$dir/main.go"
		scaffold "$templates/main_test.go.tmpl" "$dir/main_test.go"
		;;
	*)
		echo "unknown language: $lang" >&2
		exit 1
		;;
esac

input=$root/inputs/y$year/day$padded.txt

if [[ ! -e $input ]]; then
	mkdir -p "${input%/*}" || exit 1
	: >"$input" || exit 1
	echo "created: $input"
fi

echo "run: make run L=$lang YEAR=$year DAY=$n"
