package huesdk

import (
	"context"
	"fmt"
	"net/http"
	"sync/atomic"
	"testing"
	"time"
)

// These payloads are verbatim captures from a real bridge's eventstream
// (see the huetui Phase B plan), not hand-constructed from docs --
// toggling a light off, and separately dimming it, both via huectl while
// the stream was open.

const fixtureEventLightOff = `[{"creationtime":"2026-10-16T17:59:15Z","data":[{"id":"e49ce277-d3b9-41e1-b32e-67944687735e","id_v1":"/lights/6","on":{"on":false},"owner":{"rid":"3d4a3565-34fb-49e6-ae48-0cc126c8a937","rtype":"device"},"service_id":0,"type":"light"}],"id":"62c80db7-111b-4feb-85b0-916be77bb65c","type":"update"}]`

// fixtureEventToggleCascade is the observed multi-item shape: one SSE
// message whose data array carries both the light's own delta and the
// grouped_light cascades (bridge_home/room/zone) it triggered, together.
const fixtureEventToggleCascade = `[{"creationtime":"2026-10-16T17:59:52Z","data":[{"id":"e49ce277-d3b9-41e1-b32e-67944687735e","id_v1":"/lights/6","on":{"on":false},"owner":{"rid":"3d4a3565-34fb-49e6-ae48-0cc126c8a937","rtype":"device"},"service_id":0,"type":"light"}],"id":"c901d54b-66a3-4f62-b789-39092c08062e","type":"update"},{"creationtime":"2026-10-16T17:59:52Z","data":[{"dimming":{"brightness":85.71},"id":"84b12a06-f886-4111-b2c7-0f74233e4c02","id_v1":"/groups/0","owner":{"rid":"e6070fd1-751a-4c4b-b821-f4acca20a7e7","rtype":"bridge_home"},"type":"grouped_light"},{"dimming":{"brightness":100.0},"id":"ad5f7563-b19b-4918-a2d8-58e760f41d58","id_v1":"/groups/81","owner":{"rid":"50b7dba8-8b0b-43fe-8614-561f3d2c3fc4","rtype":"room"},"type":"grouped_light"}],"id":"08acdd5b-ba6d-436c-bd4b-c3683114fed5","type":"update"}]`

const fixtureEventDimmingOnly = `[{"creationtime":"2026-10-16T17:59:49Z","data":[{"dimming":{"brightness":77.08},"id":"e49ce277-d3b9-41e1-b32e-67944687735e","id_v1":"/lights/6","owner":{"rid":"3d4a3565-34fb-49e6-ae48-0cc126c8a937","rtype":"device"},"service_id":0,"type":"light"}],"id":"7770b72e-8b26-49f0-942c-1fbd5de938b5","type":"update"}]`

func TestParseEventBatch_SingleResource(t *testing.T) {
	batch, err := parseEventBatch(fixtureEventLightOff)
	if err != nil {
		t.Fatalf("parseEventBatch() error = %v", err)
	}
	if len(batch) != 1 {
		t.Fatalf("len(batch) = %d, want 1", len(batch))
	}

	ev := batch[0]
	if ev.Type != EventUpdate {
		t.Errorf("ev.Type = %q, want %q", ev.Type, EventUpdate)
	}
	if !ev.CreationTime.Equal(time.Date(2026, 10, 16, 17, 59, 15, 0, time.UTC)) {
		t.Errorf("ev.CreationTime = %v, want 2026-10-16T17:59:15Z", ev.CreationTime)
	}
	if len(ev.Data) != 1 {
		t.Fatalf("len(ev.Data) = %d, want 1", len(ev.Data))
	}

	res := ev.Data[0]
	if res.ID != "e49ce277-d3b9-41e1-b32e-67944687735e" || res.RType != "light" {
		t.Errorf("res = %+v, unexpected ID/RType", res)
	}
	if res.Owner == nil || res.Owner.RID != "3d4a3565-34fb-49e6-ae48-0cc126c8a937" || res.Owner.RType != "device" {
		t.Errorf("res.Owner = %+v, unexpected", res.Owner)
	}

	var le LightEvent
	if err := res.Decode(&le); err != nil {
		t.Fatalf("Decode() error = %v", err)
	}
	if le.On == nil || le.On.On {
		t.Errorf("le.On = %+v, want non-nil On{On: false}", le.On)
	}
	if le.Dimming != nil || le.Color != nil || le.ColorTemperature != nil {
		t.Errorf("le = %+v, want every other field nil since the delta only carried \"on\"", le)
	}
}

func TestParseEventBatch_MultipleEventsAndResourcesInOneMessage(t *testing.T) {
	batch, err := parseEventBatch(fixtureEventToggleCascade)
	if err != nil {
		t.Fatalf("parseEventBatch() error = %v", err)
	}
	if len(batch) != 2 {
		t.Fatalf("len(batch) = %d, want 2 events in one message", len(batch))
	}
	if len(batch[0].Data) != 1 {
		t.Errorf("len(batch[0].Data) = %d, want 1 (the light itself)", len(batch[0].Data))
	}
	if len(batch[1].Data) != 2 {
		t.Fatalf("len(batch[1].Data) = %d, want 2 (bridge_home + room grouped_light cascade)", len(batch[1].Data))
	}

	var gle GroupedLightEvent
	if err := batch[1].Data[0].Decode(&gle); err != nil {
		t.Fatalf("Decode() error = %v", err)
	}
	if gle.Dimming == nil || gle.Dimming.Brightness != 85.71 {
		t.Errorf("gle.Dimming = %+v, want brightness 85.71", gle.Dimming)
	}
	if gle.On != nil {
		t.Errorf("gle.On = %+v, want nil since the cascade delta only carried \"dimming\"", gle.On)
	}
	if batch[1].Data[1].RType != "grouped_light" || batch[1].Data[1].Owner.RType != "room" {
		t.Errorf("batch[1].Data[1] = %+v, unexpected", batch[1].Data[1])
	}
}

func TestResourceEvent_DecodeSparseFieldsLeaveOthersNil(t *testing.T) {
	batch, err := parseEventBatch(fixtureEventDimmingOnly)
	if err != nil {
		t.Fatalf("parseEventBatch() error = %v", err)
	}

	var le LightEvent
	if err := batch[0].Data[0].Decode(&le); err != nil {
		t.Fatalf("Decode() error = %v", err)
	}
	if le.Dimming == nil || le.Dimming.Brightness != 77.08 {
		t.Errorf("le.Dimming = %+v, want brightness 77.08", le.Dimming)
	}
	if le.On != nil || le.Color != nil || le.ColorTemperature != nil {
		t.Errorf("le = %+v, want every field but Dimming nil", le)
	}
}

func TestParseEventBatch_InvalidJSON(t *testing.T) {
	if _, err := parseEventBatch("not json"); err == nil {
		t.Error("parseEventBatch(invalid) error = nil, want an error")
	}
}

// sseHandler serves a scripted sequence of SSE messages, closing the
// connection after each scripted batch of lines (simulating the bridge
// dropping the connection) except for the final one, which it holds open
// until the request's context is canceled -- so a test can control
// exactly how many reconnects happen.
type sseHandler struct {
	connections [][]string // each inner slice is the lines sent on that connection
	calls       atomic.Int32
}

func (h *sseHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	n := int(h.calls.Add(1)) - 1
	if n >= len(h.connections) {
		n = len(h.connections) - 1
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "no flusher", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.WriteHeader(http.StatusOK)
	for _, line := range h.connections[n] {
		fmt.Fprintln(w, line)
		flusher.Flush()
	}
	if n == len(h.connections)-1 {
		<-r.Context().Done()
	}
}

func TestClient_Events_ParsesFromRealConnection(t *testing.T) {
	handler := &sseHandler{connections: [][]string{
		{": hi", "", "id: 1:0", "data: " + fixtureEventLightOff, ""},
	}}
	c, _ := newTestClient(t, handler.ServeHTTP)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	events, errs := c.Events(ctx)

	select {
	case ev := <-events:
		if ev.Data[0].ID != "e49ce277-d3b9-41e1-b32e-67944687735e" {
			t.Errorf("ev.Data[0].ID = %q, unexpected", ev.Data[0].ID)
		}
	case err := <-errs:
		t.Fatalf("unexpected error before any event: %v", err)
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for event")
	}
}

func TestClient_Events_ReconnectsAfterConnectionCloses(t *testing.T) {
	handler := &sseHandler{connections: [][]string{
		{": hi", "", "id: 1:0", "data: " + fixtureEventLightOff, ""},    // first connection: one event, then closes
		{": hi", "", "id: 2:0", "data: " + fixtureEventDimmingOnly, ""}, // second connection: one event, held open
	}}
	c, _ := newTestClient(t, handler.ServeHTTP)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	events, errs := c.Events(ctx)

	first := recvEvent(t, events, errs)
	if first.Data[0].ID != "e49ce277-d3b9-41e1-b32e-67944687735e" {
		t.Errorf("first event resource ID = %q, unexpected", first.Data[0].ID)
	}

	// The first connection closing must surface as an error before the
	// retry -- a reconnect must never be silent.
	select {
	case err := <-errs:
		if err == nil {
			t.Fatal("errs delivered a nil error")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for the disconnect error")
	}

	second := recvEvent(t, events, errs)
	var le LightEvent
	if err := second.Data[0].Decode(&le); err != nil {
		t.Fatalf("Decode() error = %v", err)
	}
	if le.Dimming == nil || le.Dimming.Brightness != 77.08 {
		t.Errorf("second event's light delta = %+v, want the dimming-only fixture", le)
	}

	if handler.calls.Load() < 2 {
		t.Errorf("handler was called %d times, want at least 2 (a reconnect happened)", handler.calls.Load())
	}
}

func TestClient_Events_StopsAndClosesChannelsOnContextCancel(t *testing.T) {
	handler := &sseHandler{connections: [][]string{
		{": hi", ""},
	}}
	c, _ := newTestClient(t, handler.ServeHTTP)

	ctx, cancel := context.WithCancel(context.Background())
	events, errs := c.Events(ctx)
	cancel()

	deadline := time.After(5 * time.Second)
	eventsClosed, errsClosed := false, false
	for !eventsClosed || !errsClosed {
		select {
		case _, ok := <-events:
			if !ok {
				eventsClosed = true
			}
		case _, ok := <-errs:
			if !ok {
				errsClosed = true
			}
		case <-deadline:
			t.Fatal("timed out waiting for both channels to close")
		}
	}
}

func recvEvent(t *testing.T, events <-chan Event, errs <-chan error) Event {
	t.Helper()
	for {
		select {
		case ev := <-events:
			return ev
		case err := <-errs:
			if err != nil {
				continue // a reconnect error on the way to the next connection
			}
		case <-time.After(5 * time.Second):
			t.Fatal("timed out waiting for an event")
		}
	}
}

func TestClient_Events_ConnectFailureIsReportedOnErrs(t *testing.T) {
	c := New("127.0.0.1:1") // nothing listens here

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	_, errs := c.Events(ctx)

	select {
	case err := <-errs:
		if err == nil {
			t.Error("expected a non-nil connect error")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for a connect error")
	}
}
