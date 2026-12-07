package authority

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"testing"

	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/store"
)

type canceledReservationReader struct{ ReadOnlyAt }

func (r canceledReservationReader) ListPackageReservations(ctx context.Context, episode string) ([]store.PackageReservation, error) {
	ctx, cancel := context.WithCancel(ctx)
	cancel()
	return r.ReadOnlyAt.ListPackageReservations(ctx, episode)
}

func TestPackageWorkerHydration(t *testing.T) {
	const episode, otherEpisode = "ep", "ep-other"
	const now, scope = 1000, "package:packages/san"
	reservation := store.PackageReservation{Scope: scope, ParentDev: 1, ParentIno: 2, RootDev: 3, RootIno: 4}
	write := broker.Capability{Effect: broker.EffectWorkspaceWrite, Scope: scope, Budget: 5, ExpiresAt: now + 10}
	expiredWrite := write
	expiredWrite.ExpiresAt = now - 1
	read := broker.Capability{Effect: broker.EffectWorkspaceRead, Scope: broker.WorkspaceScope, Budget: 7, ExpiresAt: now + 10}
	broadWrite := write
	broadWrite.Scope = broker.WorkspaceScope

	for _, name := range []string{"stored-mixed-grants", "other-episode", "missing-or-other-scope",
		"expired-worker-live-read", "live-resolver-closed", "malformed-evidence", "reservation-read-error"} {
		t.Run(name, func(t *testing.T) {
			must := func(err error) {
				t.Helper()
				if err != nil {
					t.Fatal(err)
				}
			}
			ctx := boundedTestContext(t)
			path := filepath.Join(t.TempDir(), store.CredentialsFileName)
			writer, err := store.OpenCredentials(path)
			must(err)
			t.Cleanup(func() { _ = writer.Close() })
			reader := ReadOnlyAt(path)
			var tokenNumber int
			// Persist directly to model stored rows that could bypass today's mint checks.
			commit := func(ep string, r *store.PackageReservation, grants ...broker.Capability) string {
				t.Helper()
				tokenNumber++
				token := fmt.Sprintf("%064x", tokenNumber)
				encoded, err := json.Marshal(grants)
				must(err)
				row := store.SessionRow{CredentialID: hashHexToken(token), EpisodeID: ep,
					GrantsJSON: string(encoded), CreatedAt: now - 10, ExpiresAt: now + 20}
				if r == nil {
					must(writer.MintSession(ctx, row))
				} else {
					must(writer.MintSessionWithPackageReservation(ctx, row, *r))
				}
				return "Bearer " + token
			}
			staged := func(st packageWorkerReader, header string) ResolveOutcome {
				t.Helper()
				out, err := resolvePackageWorker(ctx, st, header, now)
				must(err)
				return out
			}
			refused := func(label string, out ResolveOutcome) {
				t.Helper()
				if out.Success != nil || out.Denied == nil || *out.Denied != DenialUnknown {
					t.Errorf("%s: got success=%t denial=%v, want DenialUnknown", label, out.Success != nil, out.Denied)
				}
			}
			bound := func(out ResolveOutcome, grants ...broker.Capability) {
				t.Helper()
				binding := out.Success
				if out.Denied != nil || binding == nil || binding.EpisodeID != episode ||
					binding.PackageReservation == nil || *binding.PackageReservation != reservation ||
					!slices.Equal(binding.Caps, grants) {
					t.Fatalf("worker binding = %+v, want the durable reservation and complete grants %v", binding, grants)
				}
			}

			switch name {
			case "stored-mixed-grants":
				refused("expired scoped Write with live broad Write", staged(reader, commit(episode, &reservation, expiredWrite, broadWrite)))
			case "other-episode":
				commit(otherEpisode, &reservation, write)
				refused("same scope reserved only in another episode", staged(reader, commit(episode, nil, write)))
			case "missing-or-other-scope":
				wrong := reservation
				wrong.Scope = "package:packages/other"
				refused("wrong-root reservation", staged(reader, commit(episode, &wrong, write)))
				refused("missing reservation", staged(reader, commit(otherEpisode, nil, write)))
			case "expired-worker-live-read":
				header := commit(episode, &reservation, expiredWrite, read)
				bound(staged(reader, header), expiredWrite, read)
				reopened, err := store.OpenCredentialsReadOnlyContext(ctx, path)
				must(err)
				defer reopened.Close()
				bound(staged(reopened, header), expiredWrite, read)
			case "live-resolver-closed":
				header := commit(episode, &reservation, write, read)
				bound(staged(reader, header), write, read)
				live := New(reader)
				refused("live resolver for committed worker", resolveNow(t, live, header, now))
				ordinary := "Bearer " + mintTestToken(t, writer, episode, []broker.Capability{read}, 20, now)
				out := resolveNow(t, live, ordinary, now)
				if out.Success == nil || out.Denied != nil || out.Success.EpisodeID != episode ||
					out.Success.PackageReservation != nil || !slices.Equal(out.Success.Caps, []broker.Capability{read}) {
					t.Fatalf("ordinary credentials failed to resolve: %+v", out)
				}
			case "malformed-evidence":
				invalid := read
				invalid.Scope = scope
				refused("malformed reserved grant", staged(reader, commit(episode, &reservation, invalid)))
				refused("malformed episode key", staged(reader, commit("invalid/ep", nil, write)))
			case "reservation-read-error":
				header := commit(episode, &reservation, write)
				out, err := resolvePackageWorker(ctx, canceledReservationReader{reader}, header, now)
				if !errors.Is(err, context.Canceled) || out != (ResolveOutcome{}) {
					t.Fatalf("reservation read = %+v, %v, want context.Canceled and zero outcome", out, err)
				}
				absent := ReadOnlyAt(filepath.Join(t.TempDir(), "absent.db"))
				if _, err := absent.ListPackageReservations(context.Background(), episode); !errors.Is(err, store.ErrNoDeadline) {
					t.Fatalf("deadline-free reservation read = %v, want ErrNoDeadline before opening", err)
				}
			}
		})
	}
}
