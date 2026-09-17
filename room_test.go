package huesdk

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

const fixtureRoom = `{
	"id": "room-1",
	"children": [{"rid": "device-1", "rtype": "device"}],
	"services": [{"rid": "grouped-light-1", "rtype": "grouped_light"}],
	"metadata": {"name": "Kitchen", "archetype": "kitchen"},
	"type": "room"
}`

func TestGetRooms_Success(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/clip/v2/resource/room" {
			t.Errorf("request path = %q, want %q", r.URL.Path, "/clip/v2/resource/room")
		}
		w.Write([]byte(`{"errors":[],"data":[` + fixtureRoom + `]}`))
	})

	rooms, err := c.GetRooms(context.Background())
	if err != nil {
		t.Fatalf("GetRooms() error = %v", err)
	}
	if len(rooms) != 1 {
		t.Fatalf("len(rooms) = %d, want 1", len(rooms))
	}
	r := rooms[0]
	if r.ID != "room-1" || r.Metadata != (Metadata{Name: "Kitchen", Archetype: "kitchen"}) {
		t.Errorf("rooms[0] = %+v, unexpected values", r)
	}
	if len(r.Children) != 1 || r.Children[0].RID != "device-1" {
		t.Errorf("rooms[0].Children = %+v, unexpected values", r.Children)
	}
}

func TestGetRoom_Success(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/clip/v2/resource/room/room-1" {
			t.Errorf("request path = %q, want %q", r.URL.Path, "/clip/v2/resource/room/room-1")
		}
		w.Write([]byte(`{"errors":[],"data":[` + fixtureRoom + `]}`))
	})

	room, err := c.GetRoom(context.Background(), "room-1")
	if err != nil {
		t.Fatalf("GetRoom() error = %v", err)
	}
	if room.ID != "room-1" {
		t.Errorf("room.ID = %q, want %q", room.ID, "room-1")
	}
}

func TestGetRoom_NotFound(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[],"data":[]}`))
	})

	_, err := c.GetRoom(context.Background(), "missing")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("GetRoom() error = %v, want ErrNotFound", err)
	}
}

func TestCreateRoom_Success(t *testing.T) {
	var gotMethod, gotPath string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Write([]byte(`{"errors":[],"data":[{"rid":"room-1","rtype":"room"}]}`))
	})

	ref, err := c.CreateRoom(context.Background(), RoomCreate{
		Children: []ResourceRef{{RID: "device-1", RType: "device"}},
		Metadata: Metadata{Name: "Kitchen", Archetype: "kitchen"},
	})
	if err != nil {
		t.Fatalf("CreateRoom() error = %v", err)
	}
	if want := (ResourceRef{RID: "room-1", RType: "room"}); ref != want {
		t.Errorf("ref = %+v, want %+v", ref, want)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want POST", gotMethod)
	}
	if gotPath != "/clip/v2/resource/room" {
		t.Errorf("path = %q, want %q", gotPath, "/clip/v2/resource/room")
	}
}

func TestCreateRoom_BridgeErrorEnvelope(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[{"description":"invalid children"}],"data":[]}`))
	})

	_, err := c.CreateRoom(context.Background(), RoomCreate{Metadata: Metadata{Name: "x"}})
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("CreateRoom() error = %v, want *APIError", err)
	}
}

func TestUpdateRoom_Success(t *testing.T) {
	var gotMethod, gotPath string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Write([]byte(`{"errors":[],"data":[{"rid":"room-1","rtype":"room"}]}`))
	})

	ref, err := c.UpdateRoom(context.Background(), "room-1", RoomUpdate{
		Metadata: &Metadata{Name: "Dining Room"},
	})
	if err != nil {
		t.Fatalf("UpdateRoom() error = %v", err)
	}
	if want := (ResourceRef{RID: "room-1", RType: "room"}); ref != want {
		t.Errorf("ref = %+v, want %+v", ref, want)
	}
	if gotMethod != http.MethodPut {
		t.Errorf("method = %q, want PUT", gotMethod)
	}
	if gotPath != "/clip/v2/resource/room/room-1" {
		t.Errorf("path = %q, want %q", gotPath, "/clip/v2/resource/room/room-1")
	}
}

func TestDeleteRoom_Success(t *testing.T) {
	var gotMethod, gotPath string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Write([]byte(`{"errors":[],"data":[{"rid":"room-1","rtype":"room"}]}`))
	})

	ref, err := c.DeleteRoom(context.Background(), "room-1")
	if err != nil {
		t.Fatalf("DeleteRoom() error = %v", err)
	}
	if want := (ResourceRef{RID: "room-1", RType: "room"}); ref != want {
		t.Errorf("ref = %+v, want %+v", ref, want)
	}
	if gotMethod != http.MethodDelete {
		t.Errorf("method = %q, want DELETE", gotMethod)
	}
	if gotPath != "/clip/v2/resource/room/room-1" {
		t.Errorf("path = %q, want %q", gotPath, "/clip/v2/resource/room/room-1")
	}
}

func TestDeleteRoom_EmptyDataArray(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[],"data":[]}`))
	})

	_, err := c.DeleteRoom(context.Background(), "room-1")
	if err == nil {
		t.Fatal("DeleteRoom() error = nil, want error for empty data array")
	}
}

func TestGetRooms_MalformedJSON(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("not json"))
	})

	if _, err := c.GetRooms(context.Background()); err == nil {
		t.Fatal("GetRooms() error = nil, want error")
	}
}

func TestGetRooms_Non2xxStatus(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"errors":[],"data":[]}`))
	})

	if _, err := c.GetRooms(context.Background()); err == nil {
		t.Fatal("GetRooms() error = nil, want error")
	}
}
