package store

import (
	"context"
	"fmt"

	"github.com/sunholo-data/ailang-world/host/hashref"
)

// CommitFinishRecord installs the record and its heads at one durable cutoff.
// Repair can advance only the episode head named by the old used-head record.
func (s *Store) CommitFinishRecord(ctx context.Context, episode, used string, previous hashref.HashRef, obj Object, repair bool) (err error) {
	if err := s.checkQuarantine(); err != nil {
		return err
	}
	if err := requireDeadline(ctx); err != nil {
		return err
	}
	const op = "commit finish record"
	defer func() { err = notCommitted(ctx, op, err) }()
	if err := verifyObject(obj); err != nil {
		return err
	}
	tx, err := s.beginDurable(ctx, op)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if used != "" {
		actual, found, err := registryHeadTx(ctx, tx, used)
		if err != nil {
			return err
		}
		var expect hashref.HashRef
		if repair {
			expect = obj.Hash
		}
		if actual != expect {
			return &RegistryCASConflict{Name: used, Expected: expect, Actual: actual, HadHead: found}
		}
	}
	actual, found, err := registryHeadTx(ctx, tx, episode)
	if err != nil {
		return err
	}
	if repair && actual == obj.Hash {
		return nil
	}
	if actual != previous {
		return &RegistryCASConflict{Name: episode, Expected: previous, Actual: actual, HadHead: found}
	}
	if err := putObjectTx(ctx, tx, obj); err != nil {
		return fmt.Errorf("store: %s: %w", op, err)
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO epoch_registry_heads(registry_name,object_ref)
		SELECT ?,? UNION ALL SELECT ?,? WHERE ?<>'' AND NOT ?
		ON CONFLICT(registry_name) DO UPDATE SET object_ref=excluded.object_ref`,
		episode, obj.Hash.String(), used, obj.Hash.String(), used, repair); err != nil {
		return err
	}
	return s.finishDurable(ctx, op, tx)
}
