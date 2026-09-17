package huesdk

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

const fixtureBehaviorScriptFormula = `{
	"id": "formula-1",
	"description": "Custom formula",
	"configuration_schema": {"type": "object"},
	"version": "1.0.0",
	"metadata": {"name": "My Formula", "category": "automation"},
	"language": "hsl",
	"content": {"steps": []},
	"type": "behavior_script_formula"
}`

func TestGetBehaviorScriptFormulas_Success(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/clip/v2/resource/behavior_script_formula" {
			t.Errorf("request path = %q, want %q", r.URL.Path, "/clip/v2/resource/behavior_script_formula")
		}
		w.Write([]byte(`{"errors":[],"data":[` + fixtureBehaviorScriptFormula + `]}`))
	})

	formulas, err := c.GetBehaviorScriptFormulas(context.Background())
	if err != nil {
		t.Fatalf("GetBehaviorScriptFormulas() error = %v", err)
	}
	if len(formulas) != 1 || formulas[0].Language != "hsl" {
		t.Errorf("formulas = %+v, unexpected values", formulas)
	}
}

func TestGetBehaviorScriptFormula_NotFound(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[],"data":[]}`))
	})

	_, err := c.GetBehaviorScriptFormula(context.Background(), "missing")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("GetBehaviorScriptFormula() error = %v, want ErrNotFound", err)
	}
}

func TestCreateBehaviorScriptFormula_Success(t *testing.T) {
	var gotMethod, gotPath string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Write([]byte(`{"errors":[],"data":[{"rid":"formula-1","rtype":"behavior_script_formula"}]}`))
	})

	ref, err := c.CreateBehaviorScriptFormula(context.Background(), BehaviorScriptFormulaCreate{
		Description: "Custom formula",
	})
	if err != nil {
		t.Fatalf("CreateBehaviorScriptFormula() error = %v", err)
	}
	if want := (ResourceRef{RID: "formula-1", RType: "behavior_script_formula"}); ref != want {
		t.Errorf("ref = %+v, want %+v", ref, want)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want POST", gotMethod)
	}
	if gotPath != "/clip/v2/resource/behavior_script_formula" {
		t.Errorf("path = %q, want %q", gotPath, "/clip/v2/resource/behavior_script_formula")
	}
}

func TestCreateBehaviorScriptFormula_BridgeErrorEnvelope(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[{"description":"formula creation restricted"}],"data":[]}`))
	})

	_, err := c.CreateBehaviorScriptFormula(context.Background(), BehaviorScriptFormulaCreate{Description: "x"})
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("CreateBehaviorScriptFormula() error = %v, want *APIError", err)
	}
}

func TestDeleteBehaviorScriptFormula_Success(t *testing.T) {
	var gotMethod, gotPath string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Write([]byte(`{"errors":[],"data":[{"rid":"formula-1","rtype":"behavior_script_formula"}]}`))
	})

	ref, err := c.DeleteBehaviorScriptFormula(context.Background(), "formula-1")
	if err != nil {
		t.Fatalf("DeleteBehaviorScriptFormula() error = %v", err)
	}
	if want := (ResourceRef{RID: "formula-1", RType: "behavior_script_formula"}); ref != want {
		t.Errorf("ref = %+v, want %+v", ref, want)
	}
	if gotMethod != http.MethodDelete {
		t.Errorf("method = %q, want DELETE", gotMethod)
	}
	if gotPath != "/clip/v2/resource/behavior_script_formula/formula-1" {
		t.Errorf("path = %q, want %q", gotPath, "/clip/v2/resource/behavior_script_formula/formula-1")
	}
}

func TestGetBehaviorScriptFormulas_MalformedJSON(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("not json"))
	})

	if _, err := c.GetBehaviorScriptFormulas(context.Background()); err == nil {
		t.Fatal("GetBehaviorScriptFormulas() error = nil, want error")
	}
}
