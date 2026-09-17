package huesdk

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

const fixtureBehaviorInstance = `{
	"id": "instance-1",
	"script_id": "script-1",
	"enabled": true,
	"configuration": {"wake_time": "07:00"},
	"dependees": [{"type": "light", "target": {"rid": "light-1", "rtype": "light"}, "level": "critical"}],
	"status": "running",
	"last_error": "",
	"metadata": {"name": "Wake up routine"},
	"type": "behavior_instance"
}`

func TestGetBehaviorInstances_Success(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/clip/v2/resource/behavior_instance" {
			t.Errorf("request path = %q, want %q", r.URL.Path, "/clip/v2/resource/behavior_instance")
		}
		w.Write([]byte(`{"errors":[],"data":[` + fixtureBehaviorInstance + `]}`))
	})

	instances, err := c.GetBehaviorInstances(context.Background())
	if err != nil {
		t.Fatalf("GetBehaviorInstances() error = %v", err)
	}
	if len(instances) != 1 || !instances[0].Enabled || instances[0].Status != "running" {
		t.Errorf("instances = %+v, unexpected values", instances)
	}
	if len(instances[0].Dependees) != 1 || instances[0].Dependees[0].Target.RID != "light-1" {
		t.Errorf("instances[0].Dependees = %+v, unexpected values", instances[0].Dependees)
	}
	if len(instances[0].Configuration) == 0 {
		t.Error("instances[0].Configuration is empty, want raw JSON")
	}
}

func TestGetBehaviorInstance_NotFound(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[],"data":[]}`))
	})

	_, err := c.GetBehaviorInstance(context.Background(), "missing")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("GetBehaviorInstance() error = %v, want ErrNotFound", err)
	}
}

func TestCreateBehaviorInstance_Success(t *testing.T) {
	var gotMethod, gotPath string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Write([]byte(`{"errors":[],"data":[{"rid":"instance-1","rtype":"behavior_instance"}]}`))
	})

	ref, err := c.CreateBehaviorInstance(context.Background(), BehaviorInstanceCreate{
		ScriptID:      "script-1",
		Enabled:       true,
		Configuration: []byte(`{"wake_time":"07:00"}`),
	})
	if err != nil {
		t.Fatalf("CreateBehaviorInstance() error = %v", err)
	}
	if want := (ResourceRef{RID: "instance-1", RType: "behavior_instance"}); ref != want {
		t.Errorf("ref = %+v, want %+v", ref, want)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want POST", gotMethod)
	}
	if gotPath != "/clip/v2/resource/behavior_instance" {
		t.Errorf("path = %q, want %q", gotPath, "/clip/v2/resource/behavior_instance")
	}
}

func TestCreateBehaviorInstance_BridgeErrorEnvelope(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[{"description":"invalid configuration"}],"data":[]}`))
	})

	_, err := c.CreateBehaviorInstance(context.Background(), BehaviorInstanceCreate{ScriptID: "script-1"})
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("CreateBehaviorInstance() error = %v, want *APIError", err)
	}
}

func TestUpdateBehaviorInstance_Success(t *testing.T) {
	var gotMethod, gotPath string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Write([]byte(`{"errors":[],"data":[{"rid":"instance-1","rtype":"behavior_instance"}]}`))
	})

	enabled := false
	ref, err := c.UpdateBehaviorInstance(context.Background(), "instance-1", BehaviorInstanceUpdate{Enabled: &enabled})
	if err != nil {
		t.Fatalf("UpdateBehaviorInstance() error = %v", err)
	}
	if want := (ResourceRef{RID: "instance-1", RType: "behavior_instance"}); ref != want {
		t.Errorf("ref = %+v, want %+v", ref, want)
	}
	if gotMethod != http.MethodPut {
		t.Errorf("method = %q, want PUT", gotMethod)
	}
	if gotPath != "/clip/v2/resource/behavior_instance/instance-1" {
		t.Errorf("path = %q, want %q", gotPath, "/clip/v2/resource/behavior_instance/instance-1")
	}
}

func TestDeleteBehaviorInstance_Success(t *testing.T) {
	var gotMethod, gotPath string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Write([]byte(`{"errors":[],"data":[{"rid":"instance-1","rtype":"behavior_instance"}]}`))
	})

	ref, err := c.DeleteBehaviorInstance(context.Background(), "instance-1")
	if err != nil {
		t.Fatalf("DeleteBehaviorInstance() error = %v", err)
	}
	if want := (ResourceRef{RID: "instance-1", RType: "behavior_instance"}); ref != want {
		t.Errorf("ref = %+v, want %+v", ref, want)
	}
	if gotMethod != http.MethodDelete {
		t.Errorf("method = %q, want DELETE", gotMethod)
	}
	if gotPath != "/clip/v2/resource/behavior_instance/instance-1" {
		t.Errorf("path = %q, want %q", gotPath, "/clip/v2/resource/behavior_instance/instance-1")
	}
}

func TestGetBehaviorInstances_MalformedJSON(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("not json"))
	})

	if _, err := c.GetBehaviorInstances(context.Background()); err == nil {
		t.Fatal("GetBehaviorInstances() error = nil, want error")
	}
}
