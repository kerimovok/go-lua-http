package http

import (
	"bytes"
	"io"
	"net/http"
	"time"

	lua "github.com/yuin/gopher-lua"
)

const (
	defaultTimeout = 30 * time.Second
)

// Loader loads the http module
func Loader(L *lua.LState) int {
	mod := L.SetFuncs(L.NewTable(), exports)
	L.Push(mod)
	return 1
}

var exports = map[string]lua.LGFunction{
	"get":    httpGet,
	"post":   httpPost,
	"put":    httpPut,
	"delete": httpDelete,
}

// httpGet performs a GET request
// Usage: http.get(url, headers) -> response, error
func httpGet(L *lua.LState) int {
	url := L.CheckString(1)
	headers := parseHeaders(L, 2)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		L.Push(lua.LNil)
		L.Push(lua.LString(err.Error()))
		return 2
	}

	return doRequest(L, req, headers)
}

// httpPost performs a POST request
// Usage: http.post(url, body, headers) -> response, error
func httpPost(L *lua.LState) int {
	url := L.CheckString(1)
	body := L.CheckString(2)
	headers := parseHeaders(L, 3)

	req, err := http.NewRequest("POST", url, bytes.NewBufferString(body))
	if err != nil {
		L.Push(lua.LNil)
		L.Push(lua.LString(err.Error()))
		return 2
	}

	return doRequest(L, req, headers)
}

// httpPut performs a PUT request
// Usage: http.put(url, body, headers) -> response, error
func httpPut(L *lua.LState) int {
	url := L.CheckString(1)
	body := L.CheckString(2)
	headers := parseHeaders(L, 3)

	req, err := http.NewRequest("PUT", url, bytes.NewBufferString(body))
	if err != nil {
		L.Push(lua.LNil)
		L.Push(lua.LString(err.Error()))
		return 2
	}

	return doRequest(L, req, headers)
}

// httpDelete performs a DELETE request
// Usage: http.delete(url, headers) -> response, error
func httpDelete(L *lua.LState) int {
	url := L.CheckString(1)
	headers := parseHeaders(L, 2)

	req, err := http.NewRequest("DELETE", url, nil)
	if err != nil {
		L.Push(lua.LNil)
		L.Push(lua.LString(err.Error()))
		return 2
	}

	return doRequest(L, req, headers)
}

// doRequest executes the HTTP request and returns the response
func doRequest(L *lua.LState, req *http.Request, headers map[string]string) int {
	// Set headers
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	// Set default Content-Type if not provided and body exists
	if req.Body != nil && req.Header.Get("Content-Type") == "" {
		req.Header.Set("Content-Type", "application/json")
	}

	// Create HTTP client with timeout
	client := &http.Client{
		Timeout: defaultTimeout,
	}

	// Execute request
	resp, err := client.Do(req)
	if err != nil {
		L.Push(lua.LNil)
		L.Push(lua.LString(err.Error()))
		return 2
	}
	defer resp.Body.Close()

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		L.Push(lua.LNil)
		L.Push(lua.LString(err.Error()))
		return 2
	}

	// Create response table
	responseTable := L.NewTable()
	responseTable.RawSetString("status", lua.LNumber(resp.StatusCode))
	responseTable.RawSetString("status_text", lua.LString(resp.Status))
	responseTable.RawSetString("body", lua.LString(string(body)))

	// Add headers table
	headersTable := L.NewTable()
	for k, v := range resp.Header {
		if len(v) > 0 {
			headersTable.RawSetString(k, lua.LString(v[0]))
		}
	}
	responseTable.RawSetString("headers", headersTable)

	L.Push(responseTable)
	return 1
}

// parseHeaders parses headers from Lua argument (optional table)
func parseHeaders(L *lua.LState, n int) map[string]string {
	headers := make(map[string]string)

	if L.GetTop() >= n {
		if headersTable := L.Get(n); headersTable != lua.LNil {
			if tbl, ok := headersTable.(*lua.LTable); ok {
				tbl.ForEach(func(key, val lua.LValue) {
					headers[key.String()] = val.String()
				})
			}
		}
	}

	return headers
}
