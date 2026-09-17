package huesdk

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

const fixtureGeolocation = `{
	"id": "geo-1",
	"is_configured": true,
	"sun_today": {"sunset_time": "18:32:00", "day_type": "normal_day"},
	"type": "geolocation"
}`

func TestGetGeolocations_Success(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/clip/v2/resource/geolocation" {
			t.Errorf("request path = %q, want %q", r.URL.Path, "/clip/v2/resource/geolocation")
		}
		w.Write([]byte(`{"errors":[],"data":[` + fixtureGeolocation + `]}`))
	})

	locs, err := c.GetGeolocations(context.Background())
	if err != nil {
		t.Fatalf("GetGeolocations() error = %v", err)
	}
	if len(locs) != 1 || !locs[0].IsConfigured {
		t.Errorf("locs = %+v, unexpected values", locs)
	}
	if locs[0].SunToday == nil || locs[0].SunToday.DayType != "normal_day" {
		t.Errorf("locs[0].SunToday = %+v, unexpected values", locs[0].SunToday)
	}
}

func TestGetGeolocation_NotFound(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[],"data":[]}`))
	})

	_, err := c.GetGeolocation(context.Background(), "missing")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("GetGeolocation() error = %v, want ErrNotFound", err)
	}
}

func TestUpdateGeolocation_Success(t *testing.T) {
	var gotMethod, gotPath string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Write([]byte(`{"errors":[],"data":[{"rid":"geo-1","rtype":"geolocation"}]}`))
	})

	ref, err := c.UpdateGeolocation(context.Background(), "geo-1", GeolocationUpdate{Longitude: 4.895, Latitude: 52.37})
	if err != nil {
		t.Fatalf("UpdateGeolocation() error = %v", err)
	}
	if want := (ResourceRef{RID: "geo-1", RType: "geolocation"}); ref != want {
		t.Errorf("ref = %+v, want %+v", ref, want)
	}
	if gotMethod != http.MethodPut {
		t.Errorf("method = %q, want PUT", gotMethod)
	}
	if gotPath != "/clip/v2/resource/geolocation/geo-1" {
		t.Errorf("path = %q, want %q", gotPath, "/clip/v2/resource/geolocation/geo-1")
	}
}

func TestGetGeolocations_MalformedJSON(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("not json"))
	})

	if _, err := c.GetGeolocations(context.Background()); err == nil {
		t.Fatal("GetGeolocations() error = nil, want error")
	}
}
