package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"testing"

	"github.com/sunholo-data/ailang-world/host/daemon"
	"github.com/sunholo-data/ailang-world/host/store"
)

// Observe durable stores and SQLite sidecars. Refusal witnesses must account
// for journal/card/action changes as well as the immutable World objects.
func finishRecordFixtureFiles(t *testing.T, paths ...string) [32]byte {
	t.Helper()
	h := sha256.New()
	for _, path := range paths {
		for _, suffix := range []string{"", "-wal", "-journal"} {
			raw, err := os.ReadFile(path + suffix)
			switch {
			case err == nil:
				fmt.Fprintf(h, "%s%s %d bytes %d lines %x\n", path, suffix, len(raw), bytes.Count(raw, []byte{'\n'}), sha256.Sum256(raw))
			case suffix != "" && errors.Is(err, os.ErrNotExist):
				fmt.Fprintf(h, "%s%s absent\n", path, suffix)
			default:
				t.Fatal(err)
			}
		}
	}
	return [32]byte(h.Sum(nil))
}

func (p finishRechecks) recordFieldGuards(t *testing.T, row store.OperatorActionRow, card store.OperatorFinishCard,
	j store.OperatorFinishJournal, verb store.VerbRequestRow, input daemon.FinishRequest, receipt store.OperatorFinishRecordReceipt,
	step store.OperatorStepReceipt, deny func(*testing.T, daemon.FinishRequest), denyRunner func(*testing.T)) {
	t.Helper()
	for _, tc := range []struct {
		name string
		edit func(*daemon.EpisodeFinish)
	}{
		{"forged-base", func(r *daemon.EpisodeFinish) { r.Base = r.Commit }},
		{"forged-report-digest", func(r *daemon.EpisodeFinish) { r.ReportSHA256 = finishSHA([]byte("different report")) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in, record := input, *input.Record
			tc.edit(&record)
			if record.Base == input.Record.Base && record.ReportSHA256 == input.Record.ReportSHA256 {
				t.Fatal("fixture did not change the record")
			}
			in.Record = &record
			deny(t, in)
		})
	}
	setRecord := func(t *testing.T, field string, value, original any) {
		t.Helper()
		sql := "UPDATE operator_action_steps SET " + field + "=? WHERE kind='record' AND action_id=?"
		p.exec(t, sql, value, row.ID)
		t.Cleanup(func() { p.exec(t, sql, original, row.ID) })
	}
	withReceipt := func(t *testing.T, r store.OperatorFinishRecordReceipt) daemon.FinishRequest {
		t.Helper()
		raw := recordFixtureJSON(t, r)
		setRecord(t, "receipt", raw, step.Receipt)
		in := input
		in.Evidence = finishSHA(raw)
		return in
	}
	t.Run("forged-draft", func(t *testing.T) {
		altered := j.PR
		altered.Draft = !altered.Draft
		const q = "UPDATE operator_action_steps SET receipt=? WHERE kind='pull-request' AND action_id=?"
		p.exec(t, q, recordFixtureJSON(t, altered), row.ID)
		defer p.exec(t, q, recordFixtureJSON(t, j.PR), row.ID)
		changed := receipt
		changed.Dispatch.PR = altered
		in, record := withReceipt(t, changed), *input.Record
		record.PR.Draft = altered.Draft
		in.Record = &record
		deny(t, in)
	})
	t.Run("premature-receipt-ref", func(t *testing.T) {
		changed := receipt
		changed.Ref = input.Record.Approval
		deny(t, withReceipt(t, changed))
	})
	t.Run("daemon-record-version", func(t *testing.T) {
		// Empty Ref intentionally leaves only the route's version guard.
		setRecord(t, "version", 3, step.Version)
		deny(t, input)
	})
	t.Run("daemon-record-owner", func(t *testing.T) {
		setRecord(t, "owner", row.Owner+"-other", step.Owner)
		deny(t, input)
	})
	t.Run("dispatch-verb-episode", func(t *testing.T) {
		const q = "UPDATE verb_requests SET episode_id=? WHERE request_id=?"
		p.exec(t, q, row.Episode+"-other", card.Request)
		defer p.exec(t, q, verb.EpisodeID, card.Request)
		deny(t, input)
	})
	t.Run("runner-dispatch-evidence", func(t *testing.T) {
		changed := receipt
		changed.Dispatch.Generation++
		withReceipt(t, changed)
		denyRunner(t)
	})
	t.Run("runner-record-version", func(t *testing.T) {
		// v3 suppresses selection before recordFinish gets to validate it.
		setRecord(t, "version", 1, step.Version)
		denyRunner(t)
	})
}
