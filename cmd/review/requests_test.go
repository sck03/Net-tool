package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"networkworkbench/internal/domain"
)

func TestCreatePlanAcceptsDomainVLANBudget(t *testing.T) {
	intent := domain.Intent{}
	for port := 1; port <= 64; port++ {
		change := domain.InterfaceChange{Name: fmt.Sprintf("GigabitEthernet1/0/%d", port)}
		for vlan := 1; vlan <= domain.MaxVLANID; vlan++ {
			change.AddVLANs = append(change.AddVLANs, vlan)
		}
		intent.Interfaces = append(intent.Interfaces, change)
	}
	if err := domain.ValidateIntent(intent); err != nil {
		t.Fatal(err)
	}
	body, err := json.Marshal([]any{domain.ID(), domain.ID(), intent, "change", nil})
	if err != nil || len(body) <= 1<<20 {
		t.Fatalf("fixture must exercise the former 1 MiB boundary: %d %v", len(body), err)
	}
	request := httptest.NewRequest(http.MethodPost, "/api/CreatePlan", bytes.NewReader(body))
	args, err := decodeArguments(httptest.NewRecorder(), request, "CreatePlan")
	if err != nil || len(args) != 5 {
		t.Fatalf("valid large intent rejected: %v", err)
	}
	var decoded domain.Intent
	if err := json.Unmarshal(args[2], &decoded); err != nil {
		t.Fatal(err)
	}
	if err := domain.ValidateIntent(decoded); err != nil {
		t.Fatal(err)
	}
}

func TestReviewRequestRejectsOversizedAndTrailingData(t *testing.T) {
	for _, method := range []string{"CreatePlan", "SaveDevice"} {
		t.Run(method, func(t *testing.T) {
			body := "[]" + strings.Repeat(" ", int(requestBodyLimit(method)))
			request := httptest.NewRequest(http.MethodPost, "/api/"+method, strings.NewReader(body))
			_, err := decodeArguments(httptest.NewRecorder(), request, method)
			var oversized *http.MaxBytesError
			if !errors.As(err, &oversized) {
				t.Fatalf("oversized body did not report its budget: %v", err)
			}
		})
	}
	for _, body := range []string{"[] []", "{}", "[", "[] invalid"} {
		request := httptest.NewRequest(http.MethodPost, "/api/Info", strings.NewReader(body))
		if _, err := decodeArguments(httptest.NewRecorder(), request, "Info"); err == nil {
			t.Fatalf("malformed request accepted: %q", body)
		}
	}
}
