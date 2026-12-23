package httpapi

import (
	_ "embed"
	"encoding/json"
	"net/http"
)

const (
	tinFormID  = "demo_tin_registration"
	tinVersion = "1.0"
	tinTitle   = "Demo TIN Registration"
)

//go:embed demo_tin_registration_v1.0.pdf
var tinDocument []byte

//go:embed application.html
var applicationHTML []byte

//go:embed application.js
var applicationJS []byte

type formField struct {
	Name     string `json:"name"`
	Label    string `json:"label,omitempty"`
	Type     string `json:"type"`
	Required bool   `json:"required"`
	Format   string `json:"format,omitempty"`
	Source   string `json:"source,omitempty"`
}

type formSchema struct {
	ID      string      `json:"form_id"`
	Version string      `json:"version"`
	Title   string      `json:"title"`
	Fields  []formField `json:"fields"`
}

type departmentService struct {
	ID      string `json:"service_id"`
	Title   string `json:"title"`
	FormID  string `json:"form_id"`
	Version string `json:"form_version"`
}

type serviceCatalogue struct {
	Services []departmentService `json:"services"`
}

type requiredDocument struct {
	Type  string `json:"document_type"`
	Title string `json:"title"`
}

type formRequirements struct {
	FormID          string             `json:"form_id"`
	Version         string             `json:"version"`
	Documents       []requiredDocument `json:"required_documents"`
	ValidationRules []formField        `json:"validation_rules"`
}

func New() http.Handler {
	form := formSchema{
		ID:      tinFormID,
		Version: tinVersion,
		Title:   tinTitle,
		Fields: []formField{
			{Name: "full_name", Label: "Full name", Source: "citizen_input", Type: "string", Required: true},
			{Name: "nic_number", Label: "NIC number", Source: "citizen_input", Type: "string", Required: true},
			{Name: "date_of_birth", Label: "Date of birth", Source: "citizen_input", Type: "date", Required: true, Format: "date"},
			{Name: "gender", Label: "Gender", Source: "citizen_input", Type: "string", Required: true},
			{Name: "nationality", Label: "Nationality", Source: "citizen_input", Type: "string", Required: true},
			{Name: "preferred_language", Label: "Preferred language", Source: "citizen_input", Type: "string", Required: true},
			{Name: "address_line_1", Label: "Address line 1", Source: "citizen_input", Type: "string", Required: true},
			{Name: "address_line_2", Label: "Address line 2", Source: "citizen_input", Type: "string", Required: false},
			{Name: "district", Label: "District", Source: "citizen_input", Type: "string", Required: true},
			{Name: "province", Label: "Province", Source: "citizen_input", Type: "string", Required: true},
			{Name: "mobile_number", Label: "Mobile number", Source: "citizen_input", Type: "string", Required: true},
			{Name: "email", Label: "Email", Source: "account", Type: "string", Required: true, Format: "email"},
		},
	}
	catalogue := serviceCatalogue{Services: []departmentService{
		{ID: form.ID, Title: form.Title, FormID: form.ID, Version: form.Version},
	}}
	requirements := formRequirements{
		FormID:  form.ID,
		Version: form.Version,
		Documents: []requiredDocument{
			{Type: "nic", Title: "National Identity Card"},
		},
		ValidationRules: form.Fields,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/application", http.StatusTemporaryRedirect)
	})
	mux.HandleFunc("GET /application", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(applicationHTML)
	})
	mux.HandleFunc("GET /application.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		_, _ = w.Write(applicationJS)
	})
	mux.HandleFunc("GET /services", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, catalogue)
	})
	mux.HandleFunc("GET /forms/{form_id}", withTINForm(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, form)
	}))
	mux.HandleFunc("GET /forms/{form_id}/requirements", withTINForm(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, requirements)
	}))
	mux.HandleFunc("GET /forms/{form_id}/document", withTINForm(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/pdf")
		w.Header().Set("Content-Disposition", `attachment; filename="demo_tin_registration_v1.0.pdf"`)
		_, _ = w.Write(tinDocument)
	}))
	return mux
}

func withTINForm(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.PathValue("form_id") != tinFormID {
			writeJSON(w, http.StatusNotFound, map[string]string{
				"code":  "form_not_found",
				"error": "Form not found",
			})
			return
		}
		next(w, r)
	}
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
