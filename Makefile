LINUX_WASM_REPO     ?= goccy/linux-wasm
LINUX_WASM_VERSION  ?= v0.2.0
# linux-wasm attests its release assets from release.yml (the v* tag
# workflow), never from build.yml.
LINUX_WASM_WORKFLOW ?= goccy/linux-wasm/.github/workflows/release.yml

TARBALL         := linux_wasm2go.tar.gz
SHA256SUMS      := linux_wasm2go.sha256
RELEASE_URL      = https://github.com/$(LINUX_WASM_REPO)/releases/download/$(LINUX_WASM_VERSION)
ATTESTATION_API  = https://api.github.com/repos/$(LINUX_WASM_REPO)/attestations

# The files of this repository that are not the bundle's.
OWN_FILES := .gitignore .github/workflows/ci.yml LICENSE Makefile README.md SECURITY.md $(SHA256SUMS)

.PHONY: bundle download verify verify-release verify-complete verify-attestation build tags

## bundle: download the release's bundle, verify it, and leave the
## extracted module tree in place. Run it whenever LINUX_WASM_VERSION bumps.
bundle: download verify

## download: fetch the bundle tarball and its sha256 manifest, remove the
## files of the bundle in place (a newer one may have fewer), and extract
## the new one into the repository root. The tarball is discarded once
## unpacked.
download:
	curl -fSL --proto '=https' --tlsv1.2 -o $(TARBALL)          $(RELEASE_URL)/$(TARBALL)
	curl -fSL --proto '=https' --tlsv1.2 -o $(SHA256SUMS).new   $(RELEASE_URL)/$(SHA256SUMS)
	if [ -f $(SHA256SUMS) ]; then awk '{print $$2}' $(SHA256SUMS) | xargs rm -f; fi
	mv $(SHA256SUMS).new $(SHA256SUMS)
	tar xzf $(TARBALL)
	rm -f $(TARBALL)

## verify: every file of the bundle matches the manifest, the repository
## has no file the manifest does not list besides its own, and every file
## is a subject of the release's attestation. Any check failing aborts.
verify: verify-release verify-complete verify-attestation

## verify-release: every file the manifest lists matches its digest.
## A sanity check; not a trust anchor on its own.
verify-release:
	@echo "==> verifying in-tree files against $(SHA256SUMS)"
	@shasum -a 256 -c $(SHA256SUMS)

## verify-complete: the tracked files are the manifest's and this
## repository's own (OWN_FILES), and nothing else: a file the manifest does
## not list would be part of the module without being verified.
verify-complete:
	@set -eu; \
	tmp=$$(mktemp -d); \
	trap 'rm -rf "$$tmp"' EXIT; \
	{ awk '{print $$2}' $(SHA256SUMS) | sed 's|^\./||'; printf '%s\n' $(OWN_FILES); } | LC_ALL=C sort > "$$tmp/want"; \
	git ls-files | LC_ALL=C sort > "$$tmp/have"; \
	if ! diff "$$tmp/want" "$$tmp/have"; then \
	  echo "the tracked files are not the bundle's and the repository's own (< missing, > not in the manifest)" >&2; \
	  exit 1; \
	fi; \
	echo "==> the tracked files are the manifest's and the repository's own"

## verify-attestation: every file of the bundle is a signed subject of the
## SLSA build-provenance attestation linux-wasm's release.yml made for
## LINUX_WASM_VERSION, on a GitHub-hosted runner. The release has one
## attestation whose subjects are all the files, so its bundle is fetched
## once, anonymously, from the public attestation API, and each file is
## verified against it offline with `gh attestation verify --bundle`. No
## GitHub token is needed.
verify-attestation:
	@set -eu; \
	tmpdir=$$(mktemp -d); \
	bundle=$$tmpdir/bundle.jsonl; \
	trap 'rm -rf "$$tmpdir"' EXIT; \
	probe=$$(awk 'NR==1 {print $$2}' $(SHA256SUMS) | sed 's|^\./||'); \
	digest=$$(shasum -a 256 "$$probe" | awk '{print $$1}'); \
	echo "==> fetching the attestation bundle via $$probe (sha256:$$digest)"; \
	curl -fsSL --proto '=https' --tlsv1.2 \
	  "$(ATTESTATION_API)/sha256:$$digest" \
	  | jq -c '.attestations[].bundle' > "$$bundle"; \
	files=$$(awk '{print $$2}' $(SHA256SUMS) | sed 's|^\./||'); \
	for f in $$files; do \
	  echo "==> verifying $$f"; \
	  GH_TOKEN= GITHUB_TOKEN= gh attestation verify "$$f" \
	    -R $(LINUX_WASM_REPO) \
	    --bundle "$$bundle" \
	    --signer-workflow $(LINUX_WASM_WORKFLOW) \
	    --source-ref refs/tags/$(LINUX_WASM_VERSION) \
	    --deny-self-hosted-runners > /dev/null; \
	done; \
	echo "==> every file is a subject of the $(LINUX_WASM_VERSION) attestation"

# The directories of the bundle's modules: each package below the root is a
# module of its own (linux-wasm's cmd/bundlemodules), as the go command
# takes no module larger than 500 MiB.
MODULE_DIRS = $(sort $(patsubst %/go.mod,%,$(shell find . -name go.mod -not -path './.git/*')))

## build: sanity-build every package of every module. The bundle is
## generated code, so a successful `go build` confirms the tarball extracted
## into working modules. The modules build on one another as they are here,
## in a workspace of them all made for the build, not at their tagged
## versions.
build:
	@set -eu; \
	tmp=$$(mktemp -d); \
	trap 'rm -rf "$$tmp"' EXIT; \
	export GOWORK=$$tmp/go.work; \
	go work init $(addprefix $(CURDIR)/,$(MODULE_DIRS)); \
	go build $(addsuffix /...,$(MODULE_DIRS))

## tags: tag the commit checked out as the release LINUX_WASM_VERSION, in
## every module at once: the root module with the version, each other one
## with its directory and the version (p0/v0.3.0). The modules require one
## another at their release's version, which must be LINUX_WASM_VERSION.
## Pushing the tags is left to you: git push origin --tags.
tags:
	@set -eu; \
	versions=$$(go mod edit -json | jq -r '[.Require[]?.Version] | unique | join(" ")'); \
	if [ -n "$$versions" ] && [ "$$versions" != "$(LINUX_WASM_VERSION)" ]; then \
	  echo "the modules require one another at $$versions, not $(LINUX_WASM_VERSION)" >&2; \
	  exit 1; \
	fi; \
	for dir in $(MODULE_DIRS); do \
	  tag=$(LINUX_WASM_VERSION); \
	  if [ "$$dir" != . ]; then tag=$${dir#./}/$(LINUX_WASM_VERSION); fi; \
	  git tag "$$tag"; \
	  echo "$$tag"; \
	done
