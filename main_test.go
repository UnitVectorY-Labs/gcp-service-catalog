package main

import (
	"bytes"
	"html/template"
	"strings"
	"testing"
)

func TestFormatNumber(t *testing.T) {
	tests := []struct {
		in   int
		want string
	}{
		{0, "0"},
		{7, "7"},
		{999, "999"},
		{1000, "1,000"},
		{3056, "3,056"},
		{1234567, "1,234,567"},
		{-42, "-42"},
		{-1000, "-1,000"},
	}
	for _, tc := range tests {
		if got := formatNumber(tc.in); got != tc.want {
			t.Errorf("formatNumber(%d) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestUrlSafe(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"googleapis.com", "googleapis.com"},
		{"bigquery:v2", "bigquery_v2"},
		{"Hello World", "hello-world"},
	}
	for _, tc := range tests {
		if got := urlSafe(tc.in); got != tc.want {
			t.Errorf("urlSafe(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestTemplatesRender(t *testing.T) {
	funcMap := template.FuncMap{
		"urlize":       urlSafe,
		"formatNumber": formatNumber,
	}
	tmpl, err := template.New("").Funcs(funcMap).ParseGlob("templates/*.html")
	if err != nil {
		t.Fatalf("ParseGlob failed: %v", err)
	}

	var buf bytes.Buffer
	err = tmpl.ExecuteTemplate(&buf, "index.html", struct {
		TotalServices      int
		TotalDomains       int
		TotalApis          int
		GoogleapisCount    int
		PreferredApisCount int
		PathPrefix         string
		ActiveNav          string
	}{
		TotalServices:      3056,
		TotalDomains:       513,
		TotalApis:          528,
		GoogleapisCount:    119,
		PreferredApisCount: 410,
		PathPrefix:         "",
		ActiveNav:          "",
	})
	if err != nil {
		t.Fatalf("ExecuteTemplate(index.html) failed: %v", err)
	}
	out := buf.String()
	for _, want := range []string{"uvy.css", "uvy.js", "GCP Service Catalog", "3,056", "UnitVectorY-Labs"} {
		if !strings.Contains(out, want) {
			t.Errorf("index.html output missing %q", want)
		}
	}

	buf.Reset()
	err = tmpl.ExecuteTemplate(&buf, "service.html", Service{
		Name:          "bigquery.googleapis.com",
		Title:         "BigQuery API",
		Documentation: "A data platform for customers to create, manage, share and query data.",
		Domain:        "googleapis.com",
		FileName:      "bigquery.googleapis.com",
		PathPrefix:    "../",
		ActiveNav:     "services",
	})
	if err != nil {
		t.Fatalf("ExecuteTemplate(service.html) failed: %v", err)
	}
	svcOut := buf.String()
	for _, want := range []string{"../uvy.css", "bigquery.googleapis.com", "BigQuery API", "googleapis.com"} {
		if !strings.Contains(svcOut, want) {
			t.Errorf("service.html output missing %q", want)
		}
	}
}
