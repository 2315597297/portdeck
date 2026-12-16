## Summary
Describe the change and why it is needed.

## Verification
- [ ] `go vet ./...`
- [ ] `go test -v -count=1 ./...`
- [ ] `cd ui && npx tsc --noEmit && npm run build:embed`
- [ ] Updated docs (`README.md` / `README.zh-CN.md`) if user-facing behavior changed
