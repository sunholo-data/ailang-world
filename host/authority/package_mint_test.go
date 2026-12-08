package authority

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/store"
)

type packageMintFault struct{ *store.Credentials }

func (packageMintFault) MintSessionWithPackageReservation(context.Context, store.SessionRow, store.PackageReservation) error {
	return sql.ErrTxDone
}

func (packageMintFault) ResolveSession(context.Context, string) (store.SessionRow, bool, error) {
	return store.SessionRow{}, false, sql.ErrConnDone
}

type packageMintCommitFault struct {
	packageMintStore
	commit func(context.Context, store.SessionRow, store.PackageReservation) error
}

func (f packageMintCommitFault) MintSessionWithPackageReservation(ctx context.Context, row store.SessionRow, reservation store.PackageReservation) error {
	return f.commit(ctx, row, reservation)
}

func TestPackageMintTransaction(t *testing.T) {
	for _, name := range []string{"disjoint-roots", "expired-and-revoked-overlap", "same-root-reissue", "mixed-grants",
		"commit-failure", "interrupted-create", "commit-readback-inconclusive", "pending-request-closed",
		"commit-error-durable-credential", "commit-error-census-changed", "delivery-failure", "review-changed"} {
		t.Run(name, func(t *testing.T) {
			must := func(err error) {
				t.Helper()
				if err != nil {
					t.Fatal(err)
				}
			}
			const episode, a, b = "ep", "packages/a", "packages/b"
			ctx := boundedTestContext(t)
			root, err := filepath.EvalSymlinks(t.TempDir())
			must(err)
			must(os.Mkdir(filepath.Join(root, "packages"), 0700))
			dbPath := filepath.Join(t.TempDir(), store.CredentialsFileName)
			st, err := store.OpenCredentials(dbPath)
			must(err)
			defer st.Close()
			var writer packageMintStore = st
			var episodeLock sync.Mutex // st already holds the credentials writer lock.
			lock := func(string) (packageMintStore, func(), error) {
				episodeLock.Lock()
				return writer, episodeLock.Unlock, nil
			}
			var out bytes.Buffer
			deliver := func(token string) error { _, err := out.WriteString(token); return err }
			g := broker.Capability{Effect: broker.EffectWorkspaceWrite, Scope: "package:" + a, Budget: 5, ExpiresAt: 1010}
			now := int64(1000)
			refused := func(token, id string, row store.SessionRow, err error, want string) {
				t.Helper()
				if err == nil || !strings.Contains(err.Error(), want) || token != "" || id != "" || row != (store.SessionRow{}) || out.Len() != 0 {
					t.Fatalf("want %q and no token or credential, got error %v, output bytes %d", want, err, out.Len())
				}
			}
			mint := func(path, want string, extra ...broker.Capability) store.SessionRow {
				t.Helper()
				out.Reset()
				grant := g
				grant.Scope = "package:" + path
				review, err := broker.ReviewPackageReservation(root, grant.Scope, root)
				must(err)
				token, id, row, err := mintPackageWorker(ctx, approvedPackageMint{episode, root, root, review},
					ProfileBinding{}, append([]broker.Capability{grant}, extra...), 10, now, deliver, lock)
				if want != "" {
					refused(token, id, row, err, want)
				} else if err != nil || token == "" || token != out.String() || hashHexToken(token) != id || row.CredentialID != id {
					t.Fatalf("mint did not deliver the credential: %v", err)
				}
				return row
			}
			var wantRows, wantReservations, wantLeaves int
			switch name {
			case "disjoint-roots":
				mint(a, "")
				mint(b, "")
				wantRows, wantReservations, wantLeaves = 2, 2, 2
			case "expired-and-revoked-overlap":
				first := mint(a, "")
				now = first.ExpiresAt + 1
				must(Revoke(ctx, st, first.CredentialID))
				mint("packages", "overlaps reservation")
				mint(a+"/sub", "overlaps reservation")
				if entries, err := os.ReadDir(filepath.Join(root, a)); err != nil || len(entries) != 0 {
					t.Fatalf("overlap changed the retained leaf: %v, %v", entries, err)
				}
				wantReservations, wantLeaves = 1, 1
			case "same-root-reissue":
				mint(a, "")
				mint(a, "")
				wantRows, wantReservations, wantLeaves = 2, 1, 1
			case "mixed-grants":
				mint(a, "package worker refuses", broker.Capability{Effect: broker.EffectWorkspaceDelete, Scope: "worktree"})
			case "commit-failure":
				db, err := sql.Open("sqlite", dbPath)
				must(err)
				defer db.Close()
				_, err = db.Exec(`CREATE TRIGGER fail_mint BEFORE INSERT ON session_credentials
					BEGIN SELECT RAISE(ABORT, 'fixture insert failed'); END`)
				must(err)
				mint(a, "fixture insert failed")
			case "interrupted-create":
				path := filepath.Join(root, a)
				must(os.Mkdir(path, 0700))
				before, err := os.Stat(path)
				must(err)
				mint(a, "")
				after, err := os.Stat(path)
				if err != nil || !os.SameFile(before, after) {
					t.Fatalf("orphan directory identity changed: %v", err)
				}
				wantRows, wantReservations, wantLeaves = 1, 1, 1
			case "commit-readback-inconclusive":
				writer = packageMintFault{st}
				mint(a, sql.ErrConnDone.Error())
				wantLeaves = 1
			case "commit-error-durable-credential", "commit-error-census-changed":
				writer = packageMintCommitFault{st, func(ctx context.Context, row store.SessionRow, reservation store.PackageReservation) error {
					// Change one readback observation at a time.
					if name == "commit-error-durable-credential" {
						must(st.MintSession(ctx, row))
					} else {
						must(st.MintSessionWithPackageReservation(ctx, row, reservation))
						must(st.RevokeSession(ctx, row.CredentialID))
					}
					return sql.ErrTxDone
				}}
				mint(a, sql.ErrTxDone.Error())
				leaf, err := os.Lstat(filepath.Join(root, a))
				if os.IsNotExist(err) {
					t.Fatal("commit error removed the newly created leaf")
				}
				must(err)
				if !leaf.IsDir() {
					t.Fatal("commit error left a non-directory at the package leaf")
				}
				wantLeaves = 1
				if name == "commit-error-durable-credential" {
					wantRows = 1
				} else {
					wantReservations = 1
				}
			case "delivery-failure":
				var credentialID string
				deliver = func(token string) error {
					credentialID = hashHexToken(token)
					_, found, err := st.ResolveSession(ctx, credentialID)
					must(err)
					if !found {
						t.Fatal("delivery started before the credential was committed")
					}
					return fmt.Errorf("fixture delivery failed")
				}
				mint(a, "fixture delivery failed")
				reader, err := store.OpenCredentialsReadOnly(dbPath)
				must(err)
				defer reader.Close()
				_, found, err := reader.ResolveSession(ctx, credentialID)
				must(err)
				if found {
					t.Fatal("delivery failure left the committed credential live")
				}
				reservations, err := reader.ListPackageReservations(ctx, episode)
				must(err)
				if len(reservations) != 1 || reservations[0].Scope != g.Scope {
					t.Fatalf("delivery failure must retain the reservation for %q: %v", g.Scope, reservations)
				}
				wantReservations, wantLeaves = 1, 1
			case "review-changed":
				review, err := broker.ReviewPackageReservation(root, g.Scope, root)
				must(err)
				parent := filepath.Join(root, "packages")
				must(os.Rename(parent, parent+"-old"))
				must(os.Mkdir(parent, 0700))
				token, id, row, err := mintPackageWorker(ctx, approvedPackageMint{episode, root, root, review},
					ProfileBinding{}, []broker.Capability{g}, 10, now, deliver, lock)
				const want = "authority: approved package review changed"
				if err != nil && err.Error() != want {
					t.Fatalf("want exact authority refusal %q, got %v", want, err)
				}
				refused(token, id, row, err, want)
				entries, err := os.ReadDir(parent + "-old")
				must(err)
				if len(entries) != 0 {
					t.Fatalf("mint changed the original parent: %v", entries)
				}
			case "pending-request-closed":
				request, row := au1Request(t, st)
				request.Grants = []approval.Grant{{Effect: g.Effect, Scope: g.Scope, Budget: g.Budget}}
				must(request.Validate())
				row.RequestID = "mr-fedcba9876543210"
				row.Request, err = approval.Canonical(request)
				must(err)
				row.Digest = fmt.Sprintf("%x", sha256.Sum256(row.Request))
				must(st.PutMintRequest(ctx, row, 1000))
				g.ExpiresAt = 1010 + request.TTLSeconds
				rm := au1RequestMint(request, row)
				rm.Consume.Clock = func() int64 { return 1020 }
				token, id, session, err := MintForRequest(ctx, st, episode, ProfileBinding(request.Profile),
					[]broker.Capability{g}, request.TTLSeconds, 1010, &out, rm)
				refused(token, id, session, err, errReservedGrantScope.Error())
				assertNotMinted(t, st, row)
			}
			rows, err := st.ListEpisodeSessions(ctx, episode)
			must(err)
			entries, err := os.ReadDir(filepath.Join(root, "packages"))
			must(err)
			reservations, err := st.ListPackageReservations(ctx, episode)
			must(err)
			if len(rows) != wantRows || len(reservations) != wantReservations || len(entries) != wantLeaves {
				t.Fatalf("credentials %d, reservations %d, leaves %d; want %d, %d, %d", len(rows), len(reservations), len(entries), wantRows, wantReservations, wantLeaves)
			}
		})
	}
}
