# templates/rust: copy to .config/make/rust.mk, `include` it after base.mk.
# lefthook.yml's lanes, already whole tree; fmt is the one place cargo fmt
# writes. The workspace is rust/.
check::
	cd rust && cargo fmt --all --check
	cd rust && cargo check --workspace --all-targets --all-features

fmt::
	cd rust && cargo fmt --all

# Cargo.toml keeps its floors and the lock is what moves: cargo update never
# rewrites a manifest. cargo has no cooldown of its own on stable
# (-Z min-publish-age is nightly's), so cargo-cooldown applies cooldown.toml's
# day before the lock keeps the result.
.PHONY: bump-rust preview-rust

bump: bump-rust

preview: preview-rust

bump-rust:
	cd rust && cargo cooldown update

# cargo-cooldown has no dry run: the preview is plain cargo's, so it may list a
# release the cooldown would hold.
preview-rust:
	cd rust && cargo update --dry-run
