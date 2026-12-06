package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

func TestAgentRegisterSuccessful(t *testing.T) {
	agentInfo, err := collectInformation()
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			t.Errorf("Expected method POST, got %s", r.Method)
		}
		if r.URL.Path != "/nodes/register" {
			t.Errorf("Expected path /nodes/register, got %s", r.URL.Path)
		}
		if r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("Expected Content-Type application/json, got %s", r.Header.Get("Content-Type"))
		}
		expectedRequestBody, err := json.Marshal(newNodeRequest(agentInfo))
		if err != nil {
			t.Error(err)
			return
		}
		actualRequestBody, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
			return
		}
		if !slices.Equal(actualRequestBody, expectedRequestBody) {
			t.Errorf("Expected request body %s, got %s", expectedRequestBody, actualRequestBody)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	client := server.Client()
	err = registerAgent(client, server.URL, agentInfo)

	if err != nil {
		t.Errorf("Registration failed Error: %s", err)
	}
}

func TestAgentRegisterRejected(t *testing.T) {
	agentInfo, err := collectInformation()
	if err != nil {
		t.Fatal(err)
	}

	expectedError := "Invalid node registration"

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, expectedError, http.StatusBadRequest)
	}))
	defer server.Close()

	client := server.Client()
	err = registerAgent(client, server.URL, agentInfo)

	if err == nil {
		t.Fatal("Expected registration to fail")
	}

	if !strings.Contains(err.Error(), expectedError) {
		t.Errorf("Expected error to contain %q, got %q", expectedError, err.Error())
	}
}

func TestAgentRegisterConnectionFailure(t *testing.T) {
	agentInfo, err := collectInformation()
	if err != nil {
		t.Fatal(err)
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("Unexpected request received")
	}))
	server.Close()

	client := server.Client()
	err = registerAgent(client, server.URL, agentInfo)

	if err == nil {
		t.Fatal("Expected connection failure")
	}
}
