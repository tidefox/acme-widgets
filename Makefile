verify:
	test -z "$$(gofmt -l .)"
	go vet ./...
	go test ./...

pre-pr: verify

clean-worktrees:
	git worktree prune

.PHONY: verify pre-pr clean-worktrees
