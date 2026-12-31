package daemon

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/sunholo-data/ailang-world/host/authority"
	"github.com/sunholo-data/ailang-world/host/connector"
	"github.com/sunholo-data/ailang-world/host/hashref"
	"github.com/sunholo-data/ailang-world/host/store"
)

// Row 273 Phase 3 S3 (w-agent-messages-read-and-draft.md §§2.6, 2.7):
// Per-episode call-log provenance and content-addressed message draft
// persistence with CAS registry-head chains in World's store.
const (
	MessageDraftV1         = "world/message-draft/v1"
	MessageDraftsIndexV1   = "world/message-drafts-index/v1"
	MessageDraftsHeadV1    = "world/message-drafts/v1"
	MessagesCallIntentV1   = "world/messages-call/v1"
	MessagesCallOutcomeV1  = "world/messages-call-outcome/v1"
	MessageDraftTTLSeconds = 7 * 24 * 60 * 60

	maxMessagesCASRetries    = 3
	messagesLedgerProvenance = "daemon:ailang-messages"
)

type messagesLedgerStore interface {
	GetRegistryHead(ctx context.Context, name string) (hashref.HashRef, bool, error)
	GetObject(ctx context.Context, ref hashref.HashRef) (store.Object, bool, error)
	PutObject(ctx context.Context, o store.Object) error
	CompareAndSetRegistryHead(ctx context.Context, name string, expected, next hashref.HashRef) error
}

func messagesCallsHead(episode string) string {
	return "world/messages-calls/v1:" + episode
}

// MessageDraft is the immutable world/message-draft/v1 object addressed by its
// own SHA-256 HashRef (§2.6).
type MessageDraft struct {
	Schema          string `json:"schema"`
	Episode         string `json:"episode"`
	Connector       string `json:"connector"`
	ConnectorSHA256 string `json:"connector_sha256"`
	Inbox           string `json:"inbox"`
	From            string `json:"from"`
	Title           string `json:"title"`
	Body            string `json:"body"`
	Correlation     string `json:"correlation,omitempty"`
	TitleSHA256     string `json:"title_sha256"`
	BodySHA256      string `json:"body_sha256"`
	CreatedAt       int64  `json:"created_at"`
	ExpiresAt       int64  `json:"expires_at"`
}

// MessageDraftIndexEntry is one CAS-appended node on world/message-drafts/v1.
type MessageDraftIndexEntry struct {
	Schema    string `json:"schema"`
	DraftRef  string `json:"draft_ref"`
	Episode   string `json:"episode"`
	CreatedAt int64  `json:"created_at"`
	Previous  string `json:"previous,omitempty"`
}

// MessagesCallIntent is written to world/messages-calls/v1:<episode> BEFORE
// Gateway.Call dispatches or debits budget (§2.7 item 1).
type MessagesCallIntent struct {
	Schema          string `json:"schema"`
	Episode         string `json:"episode"`
	Connector       string `json:"connector"`
	ConnectorSHA256 string `json:"connector_sha256"`
	Tool            string `json:"tool"`
	Mode            string `json:"mode"`
	Scope           string `json:"scope,omitempty"`
	RequestSHA256   string `json:"request_sha256"`
	CreatedAt       int64  `json:"created_at"`
	Previous        string `json:"previous,omitempty"`
}

// MessagesCallOutcome is appended to world/messages-calls/v1:<episode> AFTER
// Gateway.Call and any draft persistence finish (§2.7 item 2).
type MessagesCallOutcome struct {
	Schema          string `json:"schema"`
	Episode         string `json:"episode"`
	Connector       string `json:"connector"`
	ConnectorSHA256 string `json:"connector_sha256"`
	Tool            string `json:"tool"`
	IntentRef       string `json:"intent_ref"`
	Status          string `json:"status"`
	ResponseSHA256  string `json:"response_sha256,omitempty"`
	Dropped         int    `json:"dropped"`
	RefusalCode     string `json:"refusal_code,omitempty"`
	DraftRef        string `json:"draft_ref,omitempty"`
	DurationMS      int64  `json:"duration_ms"`
	CreatedAt       int64  `json:"created_at"`
	Previous        string `json:"previous,omitempty"`
}

func (dc *daemonConnectors) clockNow() int64 {
	if dc != nil && dc.now != nil {
		return dc.now()
	}
	return time.Now().Unix()
}

func (dc *daemonConnectors) ledgerContext(ctx context.Context) (context.Context, context.CancelFunc) {
	budget := dc.commitBudget
	if budget <= 0 {
		budget = commitBudget
	}
	return context.WithTimeout(ctx, budget)
}

func newMessagesStoreObject(semanticID string, payload []byte) store.Object {
	return store.Object{
		Hash:          hashref.SumSHA256(payload),
		InterfaceHash: hashref.SumSHA256([]byte(semanticID)),
		SemanticID:    semanticID,
		Provenance:    messagesLedgerProvenance,
		Payload:       payload,
	}
}

func (dc *daemonConnectors) appendMessagesRegistryChain(
	ctx context.Context,
	headName string,
	semanticID string,
	buildPayload func(previous string) ([]byte, error),
) (hashref.HashRef, error) {
	if dc == nil || dc.store == nil {
		return hashref.HashRef{}, connector.MessagesLedgerUnavailable
	}
	// A dispatched call needs an outcome even if the client disconnected.
	// Keep intents and draft publication cancellable. One commit budget
	// covers the outcome write including all CAS retries.
	if semanticID == MessagesCallOutcomeV1 {
		ctx = context.WithoutCancel(ctx)
	}
	lctx, cancel := dc.ledgerContext(ctx)
	defer cancel()

	for attempt := 0; attempt <= maxMessagesCASRetries; attempt++ {
		prevRef, hasPrev, err := dc.store.GetRegistryHead(lctx, headName)
		if err != nil {
			return hashref.HashRef{}, connector.MessagesLedgerUnavailable
		}
		var prev string
		if hasPrev {
			prev = prevRef.String()
		}
		payload, err := buildPayload(prev)
		if err != nil {
			return hashref.HashRef{}, connector.MessagesLedgerUnavailable
		}
		obj := newMessagesStoreObject(semanticID, payload)
		if err := dc.store.PutObject(lctx, obj); err != nil {
			return hashref.HashRef{}, connector.MessagesLedgerUnavailable
		}
		err = dc.store.CompareAndSetRegistryHead(lctx, headName, prevRef, obj.Hash)
		if err == nil {
			return obj.Hash, nil
		}
		if !store.IsRegistryCASConflict(err) {
			return hashref.HashRef{}, connector.MessagesLedgerUnavailable
		}
	}
	return hashref.HashRef{}, connector.MessagesLedgerUnavailable
}

func (dc *daemonConnectors) persistMessageDraft(
	ctx context.Context,
	binding *authority.SessionBinding,
	proposal *connector.DraftProposal,
) (MessageDraft, hashref.HashRef, error) {
	if dc == nil || dc.store == nil || binding == nil || binding.EpisodeID == "" || proposal == nil {
		return MessageDraft{}, hashref.HashRef{}, connector.MessagesLedgerUnavailable
	}
	// Identity comes strictly from the authenticated SessionBinding, never from arguments (§2.6, M18).
	episode := binding.EpisodeID
	from := connector.SenderStamp(episode)

	inbox, _ := proposal.EffectiveArgs["inbox"].(string)
	title, _ := proposal.EffectiveArgs["title"].(string)
	body, _ := proposal.EffectiveArgs["message"].(string)
	correlation, _ := proposal.EffectiveArgs["correlation"].(string)

	now := dc.clockNow()
	draft := MessageDraft{
		Schema:          MessageDraftV1,
		Episode:         episode,
		Connector:       proposal.Connector,
		ConnectorSHA256: proposal.ConnectorDigest,
		Inbox:           inbox,
		From:            from,
		Title:           title,
		Body:            body,
		Correlation:     correlation,
		TitleSHA256:     hashref.SumSHA256([]byte(title)).String(),
		BodySHA256:      hashref.SumSHA256([]byte(body)).String(),
		CreatedAt:       now,
		ExpiresAt:       now + MessageDraftTTLSeconds,
	}
	draftPayload, err := json.Marshal(draft)
	if err != nil {
		return MessageDraft{}, hashref.HashRef{}, connector.MessagesLedgerUnavailable
	}
	draftObj := newMessagesStoreObject(MessageDraftV1, draftPayload)

	lctx, cancel := dc.ledgerContext(ctx)
	defer cancel()
	if err := dc.store.PutObject(lctx, draftObj); err != nil {
		return MessageDraft{}, hashref.HashRef{}, connector.MessagesLedgerUnavailable
	}

	_, err = dc.appendMessagesRegistryChain(ctx, MessageDraftsHeadV1, MessageDraftsIndexV1, func(prev string) ([]byte, error) {
		return json.Marshal(MessageDraftIndexEntry{
			Schema:    MessageDraftsIndexV1,
			DraftRef:  draftObj.Hash.String(),
			Episode:   episode,
			CreatedAt: now,
			Previous:  prev,
		})
	})
	if err != nil {
		return MessageDraft{}, hashref.HashRef{}, connector.MessagesLedgerUnavailable
	}
	return draft, draftObj.Hash, nil
}

func (dc *daemonConnectors) callMessagesWithProvenance(
	ctx context.Context,
	gw *connector.Gateway,
	binding *authority.SessionBinding,
	epCtx connector.EpisodeContext,
	preview connector.MessagesCallPreview,
	connName, toolName string,
	args map[string]any,
) (*connector.CallRecord, error) {
	if dc == nil || dc.store == nil || binding == nil || binding.EpisodeID == "" {
		return nil, fmt.Errorf("connector %s/%s: %w", connName, toolName, connector.MessagesLedgerUnavailable)
	}
	episode := binding.EpisodeID
	callHead := messagesCallsHead(episode)
	intentAt := dc.clockNow()

	intentRef, err := dc.appendMessagesRegistryChain(ctx, callHead, MessagesCallIntentV1, func(prev string) ([]byte, error) {
		return json.Marshal(MessagesCallIntent{
			Schema:          MessagesCallIntentV1,
			Episode:         episode,
			Connector:       preview.Connector,
			ConnectorSHA256: preview.ConnectorDigest,
			Tool:            preview.Tool,
			Mode:            preview.Mode,
			Scope:           preview.Scope,
			RequestSHA256:   preview.RequestSHA256,
			CreatedAt:       intentAt,
			Previous:        prev,
		})
	})
	if err != nil {
		return nil, fmt.Errorf("connector %s/%s: %w", connName, toolName, connector.MessagesLedgerUnavailable)
	}

	start := time.Now()
	rec, callErr := gw.Call(ctx, epCtx, connName, toolName, args)
	durMS := time.Since(start).Milliseconds()

	if callErr != nil {
		code := messagesRefusalCode(callErr)
		outcomeAt := dc.clockNow()
		_, outErr := dc.appendMessagesRegistryChain(ctx, callHead, MessagesCallOutcomeV1, func(prev string) ([]byte, error) {
			return json.Marshal(MessagesCallOutcome{
				Schema:          MessagesCallOutcomeV1,
				Episode:         episode,
				Connector:       preview.Connector,
				ConnectorSHA256: preview.ConnectorDigest,
				Tool:            preview.Tool,
				IntentRef:       intentRef.String(),
				Status:          "refused",
				RefusalCode:     code,
				DurationMS:      durMS,
				CreatedAt:       outcomeAt,
				Previous:        prev,
			})
		})
		if outErr != nil {
			return nil, fmt.Errorf("%w (%w)", callErr, connector.MessagesLedgerUnavailable)
		}
		return nil, callErr
	}

	if rec.Draft != nil {
		draft, draftRef, persistErr := dc.persistMessageDraft(ctx, binding, rec.Draft)
		if persistErr != nil {
			outcomeAt := dc.clockNow()
			_, _ = dc.appendMessagesRegistryChain(ctx, callHead, MessagesCallOutcomeV1, func(prev string) ([]byte, error) {
				return json.Marshal(MessagesCallOutcome{
					Schema:          MessagesCallOutcomeV1,
					Episode:         episode,
					Connector:       preview.Connector,
					ConnectorSHA256: preview.ConnectorDigest,
					Tool:            preview.Tool,
					IntentRef:       intentRef.String(),
					Status:          "refused",
					RefusalCode:     "MessagesLedgerUnavailable",
					DurationMS:      time.Since(start).Milliseconds(),
					CreatedAt:       outcomeAt,
					Previous:        prev,
				})
			})
			return nil, fmt.Errorf("connector %s/%s: %w", connName, toolName, connector.MessagesLedgerUnavailable)
		}
		rec.Draft.EpisodeID = draft.Episode
		rec.Draft.DraftRef = draftRef.String()
		rec.Draft.TitleSHA256 = draft.TitleSHA256
		rec.Draft.BodySHA256 = draft.BodySHA256
		rec.Draft.CreatedAt = draft.CreatedAt
		rec.Draft.ExpiresAt = draft.ExpiresAt
		draftBytes, err := json.Marshal(rec.Draft)
		if err != nil {
			return nil, fmt.Errorf("connector %s/%s: %w", connName, toolName, connector.MessagesLedgerUnavailable)
		}
		rec.Response = string(draftBytes)
		rec.ResponseSHA256 = hashref.SumSHA256(draftBytes).String()

		outcomeAt := dc.clockNow()
		_, outErr := dc.appendMessagesRegistryChain(ctx, callHead, MessagesCallOutcomeV1, func(prev string) ([]byte, error) {
			return json.Marshal(MessagesCallOutcome{
				Schema:          MessagesCallOutcomeV1,
				Episode:         episode,
				Connector:       preview.Connector,
				ConnectorSHA256: preview.ConnectorDigest,
				Tool:            preview.Tool,
				IntentRef:       intentRef.String(),
				Status:          "draft",
				ResponseSHA256:  rec.ResponseSHA256,
				DraftRef:        draftRef.String(),
				DurationMS:      time.Since(start).Milliseconds(),
				CreatedAt:       outcomeAt,
				Previous:        prev,
			})
		})
		if outErr != nil {
			return nil, fmt.Errorf("connector %s/%s: %w", connName, toolName, connector.MessagesLedgerUnavailable)
		}
		return rec, nil
	}

	if rec.DurationMS > 0 {
		durMS = rec.DurationMS
	}
	dropped := extractMessagesDroppedCount(toolName, rec.Response)
	outcomeAt := dc.clockNow()
	_, outErr := dc.appendMessagesRegistryChain(ctx, callHead, MessagesCallOutcomeV1, func(prev string) ([]byte, error) {
		return json.Marshal(MessagesCallOutcome{
			Schema:          MessagesCallOutcomeV1,
			Episode:         episode,
			Connector:       preview.Connector,
			ConnectorSHA256: preview.ConnectorDigest,
			Tool:            preview.Tool,
			IntentRef:       intentRef.String(),
			Status:          "ok",
			ResponseSHA256:  rec.ResponseSHA256,
			Dropped:         dropped,
			DurationMS:      durMS,
			CreatedAt:       outcomeAt,
			Previous:        prev,
		})
	})
	if outErr != nil {
		return nil, fmt.Errorf("connector %s/%s: %w", connName, toolName, connector.MessagesLedgerUnavailable)
	}
	return rec, nil
}

func extractMessagesDroppedCount(toolName, response string) int {
	if toolName != "list_messages" || response == "" {
		return 0
	}
	var payload struct {
		Dropped int `json:"dropped"`
	}
	if err := json.Unmarshal([]byte(response), &payload); err != nil {
		return 0
	}
	return payload.Dropped
}

func messagesRefusalCode(err error) string {
	var pinErr *connector.PinMismatchError
	switch {
	case errors.Is(err, connector.MessagesWriteRefused):
		return "MessagesWriteRefused"
	case errors.Is(err, connector.MessagesDraftSizeRefused):
		return "MessagesDraftSizeRefused"
	case errors.Is(err, connector.MessagesArgumentsRefused):
		return "MessagesArgumentsRefused"
	case errors.Is(err, connector.MessagesScopeRefused):
		return "MessagesScopeRefused"
	case errors.Is(err, connector.MessagesStoreUnset):
		return "MessagesStoreUnset"
	case errors.Is(err, connector.ErrBudgetExhausted):
		return "ErrBudgetExhausted"
	case errors.Is(err, connector.MessageNotInGrantedInbox):
		return "MessageNotInGrantedInbox"
	case errors.Is(err, connector.MessageTooLarge):
		return "MessageTooLarge"
	case errors.Is(err, connector.MessagesOutputTooLarge):
		return "MessagesOutputTooLarge"
	case errors.Is(err, connector.MessagesBinaryUnavailable):
		return "MessagesBinaryUnavailable"
	case errors.Is(err, connector.MessagesStoreUnavailable):
		return "MessagesStoreUnavailable"
	case errors.Is(err, connector.MessagesLedgerUnavailable):
		return "MessagesLedgerUnavailable"
	case errors.As(err, &pinErr):
		return "PinMismatch"
	default:
		return "MessagesCallRefused"
	}
}
