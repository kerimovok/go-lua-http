package http

import (
	"net/http"
	"net/http/httptest"
	"testing"

	lua "github.com/yuin/gopher-lua"
)

func TestLoader(t *testing.T) {
	L := lua.NewState()
	defer L.Close()

	L.PreloadModule("http", Loader)

	err := L.DoString(`
		local http = require("http")
		if http == nil then
			error("http module is nil")
		end
	`)
	if err != nil {
		t.Fatalf("Failed to load http module: %v", err)
	}
}

func TestGet(t *testing.T) {
	// Create a test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"message":"success"}`))
	}))
	defer server.Close()

	L := lua.NewState()
	defer L.Close()

	L.PreloadModule("http", Loader)

	script := `
		local http = require("http")
		local resp, err = http.get("` + server.URL + `")
		if err then
			error("Request failed: " .. err)
		end
		if resp.status ~= 200 then
			error("Expected status 200, got " .. resp.status)
		end
		return resp.body
	`

	err := L.DoString(script)
	if err != nil {
		t.Fatalf("GET test failed: %v", err)
	}

	body := L.Get(-1).String()
	if body != `{"message":"success"}` {
		t.Errorf("Expected body '{\"message\":\"success\"}', got %s", body)
	}
}

func TestPost(t *testing.T) {
	// Create a test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(`{"id":123}`))
	}))
	defer server.Close()

	L := lua.NewState()
	defer L.Close()

	L.PreloadModule("http", Loader)

	script := `
		local http = require("http")
		local resp, err = http.post("` + server.URL + `", '{"name":"test"}', {})
		if err then
			error("Request failed: " .. err)
		end
		if resp.status ~= 201 then
			error("Expected status 201, got " .. resp.status)
		end
		return resp.body
	`

	err := L.DoString(script)
	if err != nil {
		t.Fatalf("POST test failed: %v", err)
	}

	body := L.Get(-1).String()
	if body != `{"id":123}` {
		t.Errorf("Expected body '{\"id\":123}', got %s", body)
	}
}

func TestPut(t *testing.T) {
	// Create a test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "PUT" {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"updated":true}`))
	}))
	defer server.Close()

	L := lua.NewState()
	defer L.Close()

	L.PreloadModule("http", Loader)

	script := `
		local http = require("http")
		local resp, err = http.put("` + server.URL + `", '{"name":"updated"}', {})
		if err then
			error("Request failed: " .. err)
		end
		if resp.status ~= 200 then
			error("Expected status 200, got " .. resp.status)
		end
		return resp.body
	`

	err := L.DoString(script)
	if err != nil {
		t.Fatalf("PUT test failed: %v", err)
	}
}

func TestDelete(t *testing.T) {
	// Create a test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "DELETE" {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	L := lua.NewState()
	defer L.Close()

	L.PreloadModule("http", Loader)

	script := `
		local http = require("http")
		local resp, err = http.delete("` + server.URL + `", {})
		if err then
			error("Request failed: " .. err)
		end
		if resp.status ~= 204 then
			error("Expected status 204, got " .. resp.status)
		end
	`

	err := L.DoString(script)
	if err != nil {
		t.Fatalf("DELETE test failed: %v", err)
	}
}

func TestHeaders(t *testing.T) {
	// Create a test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		if auth != "Bearer token123" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"authenticated":true}`))
	}))
	defer server.Close()

	L := lua.NewState()
	defer L.Close()

	L.PreloadModule("http", Loader)

	script := `
		local http = require("http")
		local headers = {["Authorization"] = "Bearer token123"}
		local resp, err = http.get("` + server.URL + `", headers)
		if err then
			error("Request failed: " .. err)
		end
		if resp.status ~= 200 then
			error("Expected status 200, got " .. resp.status)
		end
	`

	err := L.DoString(script)
	if err != nil {
		t.Fatalf("Headers test failed: %v", err)
	}
}

func TestErrorHandling(t *testing.T) {
	L := lua.NewState()
	defer L.Close()

	L.PreloadModule("http", Loader)

	script := `
		local http = require("http")
		local resp, err = http.get("http://invalid-url-that-does-not-exist-12345.com")
		if err == nil then
			error("Expected error for invalid URL")
		end
	`

	err := L.DoString(script)
	if err != nil {
		t.Fatalf("Error handling test failed: %v", err)
	}
}
