package huesdk

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

const fixtureDevice = `{
	"id": "device-1",
	"owner": {"rid": "bridge-1", "rtype": "bridge"},
	"product_data": {
		"model_id": "LCT015",
		"manufacturer_name": "Signify Netherlands B.V.",
		"product_name": "Hue color lamp",
		"certified": true,
		"software_version": "1.104.3"
	},
	"metadata": {"name": "Living Room Lamp", "archetype": "sultan_bulb"},
	"services": [{"rid": "light-1", "rtype": "light"}],
	"type": "device"
}`

func TestGetDevices_Success(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/clip/v2/resource/device" {
			t.Errorf("request path = %q, want %q", r.URL.Path, "/clip/v2/resource/device")
		}
		w.Write([]byte(`{"errors":[],"data":[` + fixtureDevice + `]}`))
	})

	devices, err := c.GetDevices(context.Background())
	if err != nil {
		t.Fatalf("GetDevices() error = %v", err)
	}
	if len(devices) != 1 {
		t.Fatalf("len(devices) = %d, want 1", len(devices))
	}
	d := devices[0]
	if d.ID != "device-1" || d.Metadata.Name != "Living Room Lamp" {
		t.Errorf("devices[0] = %+v, unexpected values", d)
	}
	if d.ProductData.ModelID != "LCT015" || !d.ProductData.Certified {
		t.Errorf("devices[0].ProductData = %+v, unexpected values", d.ProductData)
	}
	if len(d.Services) != 1 || d.Services[0].RID != "light-1" {
		t.Errorf("devices[0].Services = %+v, unexpected values", d.Services)
	}
}

func TestGetDevice_Success(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/clip/v2/resource/device/device-1" {
			t.Errorf("request path = %q, want %q", r.URL.Path, "/clip/v2/resource/device/device-1")
		}
		w.Write([]byte(`{"errors":[],"data":[` + fixtureDevice + `]}`))
	})

	device, err := c.GetDevice(context.Background(), "device-1")
	if err != nil {
		t.Fatalf("GetDevice() error = %v", err)
	}
	if device.ID != "device-1" {
		t.Errorf("device.ID = %q, want %q", device.ID, "device-1")
	}
}

func TestGetDevice_NotFound(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[],"data":[]}`))
	})

	_, err := c.GetDevice(context.Background(), "missing")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("GetDevice() error = %v, want ErrNotFound", err)
	}
}

func TestUpdateDevice_Success(t *testing.T) {
	var gotMethod, gotPath string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Write([]byte(`{"errors":[],"data":[{"rid":"device-1","rtype":"device"}]}`))
	})

	ref, err := c.UpdateDevice(context.Background(), "device-1", DeviceUpdate{
		Metadata: &DeviceMetadataUpdate{Name: "New Name"},
	})
	if err != nil {
		t.Fatalf("UpdateDevice() error = %v", err)
	}
	if want := (ResourceRef{RID: "device-1", RType: "device"}); ref != want {
		t.Errorf("ref = %+v, want %+v", ref, want)
	}
	if gotMethod != http.MethodPut {
		t.Errorf("method = %q, want PUT", gotMethod)
	}
	if gotPath != "/clip/v2/resource/device/device-1" {
		t.Errorf("path = %q, want %q", gotPath, "/clip/v2/resource/device/device-1")
	}
}

func TestUpdateDevice_BridgeErrorEnvelope(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[{"description":"unauthorized"}],"data":[]}`))
	})

	_, err := c.UpdateDevice(context.Background(), "device-1", DeviceUpdate{})
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("UpdateDevice() error = %v, want *APIError", err)
	}
}

func TestDeleteDevice_Success(t *testing.T) {
	var gotMethod, gotPath string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Write([]byte(`{"errors":[],"data":[{"rid":"device-1","rtype":"device"}]}`))
	})

	ref, err := c.DeleteDevice(context.Background(), "device-1")
	if err != nil {
		t.Fatalf("DeleteDevice() error = %v", err)
	}
	if want := (ResourceRef{RID: "device-1", RType: "device"}); ref != want {
		t.Errorf("ref = %+v, want %+v", ref, want)
	}
	if gotMethod != http.MethodDelete {
		t.Errorf("method = %q, want DELETE", gotMethod)
	}
	if gotPath != "/clip/v2/resource/device/device-1" {
		t.Errorf("path = %q, want %q", gotPath, "/clip/v2/resource/device/device-1")
	}
}

func TestGetDevices_MalformedJSON(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("not json"))
	})

	if _, err := c.GetDevices(context.Background()); err == nil {
		t.Fatal("GetDevices() error = nil, want error")
	}
}

func TestGetDevices_Non2xxStatus(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"errors":[],"data":[]}`))
	})

	if _, err := c.GetDevices(context.Background()); err == nil {
		t.Fatal("GetDevices() error = nil, want error")
	}
}
