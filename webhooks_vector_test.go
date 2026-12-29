package unitpost

import (
	"net/http"
	"testing"
)

// One signing test vector, the same in every SDK's tests: a Unitpost-generated
// whsec_ secret, signed by the platform's signer.
func TestCrossSDKSigningVector(t *testing.T) {
	const secret = "whsec_CzBVep_E6Q4zWH2ix-wRNluApcrvFDle"
	const body = `{"type":"vector.test","id":"6f2d4c1a-8b3e-4f5a-9c7d-0e1f2a3b4c5d","data":{"kit":"dna"}}`
	h := http.Header{}
	h.Set("svix-id", "6f2d4c1a-8b3e-4f5a-9c7d-0e1f2a3b4c5d")
	h.Set("svix-timestamp", "1793000000")
	h.Set("svix-signature", "v1,vCbRyIyhxI/f0GMNNjOj1oHXbrygn/95aXhfLrlESeo=")
	if _, err := VerifyWebhook(body, secret, h, 1<<40); err != nil {
		t.Fatalf("the vector should verify: %v", err)
	}
	if _, err := VerifyWebhook(`{"tampered":true}`, secret, h, 1<<40); err == nil {
		t.Fatal("a changed body must not verify")
	}
}

// Signature entries dispatch on their version prefix: the right HMAC under an
// unknown version does not verify, and an unknown entry next to a v1 one is
// skipped.
func TestSignatureVersionDispatch(t *testing.T) {
	const secret = "whsec_CzBVep_E6Q4zWH2ix-wRNluApcrvFDle"
	const body = `{"type":"vector.test","id":"6f2d4c1a-8b3e-4f5a-9c7d-0e1f2a3b4c5d","data":{"kit":"dna"}}`
	hdr := func(sig string) http.Header {
		h := http.Header{}
		h.Set("svix-id", "6f2d4c1a-8b3e-4f5a-9c7d-0e1f2a3b4c5d")
		h.Set("svix-timestamp", "1793000000")
		h.Set("svix-signature", sig)
		return h
	}
	if _, err := VerifyWebhook(body, secret, hdr("v2,vCbRyIyhxI/f0GMNNjOj1oHXbrygn/95aXhfLrlESeo="), 1<<40); err == nil {
		t.Fatal("an unknown version must not verify")
	}
	if _, err := VerifyWebhook(body, secret, hdr("v2,AAAA v1,vCbRyIyhxI/f0GMNNjOj1oHXbrygn/95aXhfLrlESeo="), 1<<40); err != nil {
		t.Fatalf("v1 next to an unknown version should verify: %v", err)
	}
}

// The vector's key written in standard base64 ("+" "/"), as svix libraries expect it, verifies the same.
// Before 2026-12-20 this SDK read base64url only and refused it.
func TestVectorKeyInStandardBase64(t *testing.T) {
	const body = `{"type":"vector.test","id":"6f2d4c1a-8b3e-4f5a-9c7d-0e1f2a3b4c5d","data":{"kit":"dna"}}`
	h := http.Header{}
	h.Set("svix-id", "6f2d4c1a-8b3e-4f5a-9c7d-0e1f2a3b4c5d")
	h.Set("svix-timestamp", "1793000000")
	h.Set("svix-signature", "v1,vCbRyIyhxI/f0GMNNjOj1oHXbrygn/95aXhfLrlESeo=")
	if _, err := VerifyWebhook(body, "whsec_CzBVep/E6Q4zWH2ix+wRNluApcrvFDle", h, 1<<40); err != nil {
		t.Fatalf("the standard-base64 spelling should verify: %v", err)
	}
}

func TestWebhookEventsGivesAListForBothFormats(t *testing.T) {
	one := map[string]any{"type": "email.delivered", "event_id": "e1"}
	two := map[string]any{"type": "email.bounced", "event_id": "e2"}
	batch := WebhookEvents(map[string]any{"batch_id": "b1", "events": []any{one, two}})
	if len(batch) != 2 || batch[1].(map[string]any)["event_id"] != "e2" {
		t.Fatalf("batch: got %v", batch)
	}
	if got := WebhookEvents(map[string]any{"batch_id": "b1", "events": []any{}}); len(got) != 0 {
		t.Fatalf("empty batch: got %v", got)
	}
	single := WebhookEvents(one)
	if len(single) != 1 || single[0].(map[string]any)["event_id"] != "e1" {
		t.Fatalf("single: got %v", single)
	}
	// A single event that happens to have an "events" key is still one event.
	custom := map[string]any{"type": "order.placed", "events": []any{1, 2}}
	if got := WebhookEvents(custom); len(got) != 1 {
		t.Fatalf("custom: got %v", got)
	}
}
