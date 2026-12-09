# Clerk Fork of `nyaruka/phonenumbers`

This is Clerk's fork of [`nyaruka/phonenumbers`](https://github.com/nyaruka/phonenumbers).

## What differs from upstream

Upstream `v2` intentionally removed `GetCarrierWithPrefixForNumber` (PR #258) to stay strictly aligned with Google's Java `libphonenumber` API, while keeping the matched prefix inside `internal/prefixmapper.Mapper.ValueForNumber`.

Clerk's backend services (`clerk_go` and `protect`) bucket SMS rate limits, analytics, and fraud rules by carrier allocation prefix. This fork adds a single standalone file ([`carrier/carrier_clerk.go`](carrier/carrier_clerk.go)) exposing:

- `carrier.GetNameWithPrefixForValidNumber(number, lang) (name string, prefix int, err error)`
- `carrier.GetNameWithPrefixForNumber(number, lang) (name string, prefix int, err error)`

The module path in `go.mod` intentionally remains `github.com/nyaruka/phonenumbers/v2` so upstream syncs stay conflict-free.

## Consumer usage

In each main module's `go.mod` (note that Go ignores `replace` directives in non-main modules):

```go
require github.com/nyaruka/phonenumbers/v2 v2.1.0

replace github.com/nyaruka/phonenumbers/v2 => github.com/clerk/phonenumbers/v2 v2.1.0-clerk.1
```

## Syncing with a new upstream release

Because all Clerk additions live in standalone files (`carrier/carrier_clerk.go`, `carrier/carrier_clerk_test.go`, `CLERK.md`), syncing to a new upstream tag `v2.X.Y` is mechanical:

```bash
git fetch upstream --tags
git checkout -b sync/v2.X.Y origin/main
git merge --no-edit v2.X.Y
go test ./...
git push -u origin sync/v2.X.Y
# Open and merge PR into main, then tag the merged main commit:
git fetch origin main
git tag -a v2.X.Y-clerk.1 origin/main -m "v2.X.Y with Clerk carrier prefix helpers"
git push origin v2.X.Y-clerk.1
```

Then update the `require` and `replace` versions in `clerk/clerk_go` (`go.mod`) and `clerk/protect` (`backend/warden-go/go.mod`, `backend/cli-go/go.mod`, and `backend/nomos-go/go.mod`).
