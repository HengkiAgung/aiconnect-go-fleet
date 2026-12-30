// A stateless MCP server over Streamable HTTP, on the standard library alone: initialize, ping, tools/list and
// tools/call, each answered as one JSON body. It opens no event stream and keeps no session.
package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"slices"
)

const (
	maxBody        = 64 << 10
	parseError     = -32700
	invalidRequest = -32600
	methodNotFound = -32601
	invalidParams  = -32602
)

var errUnknownTool = errors.New("unknown tool")

// The revisions this server speaks, the newest first.
var revisions = []string{"2025-06-18", "2025-03-26"}

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

func answer(w http.ResponseWriter, status int, id json.RawMessage, result any, failure *rpcError) {
	if len(id) == 0 {
		id = json.RawMessage("null")
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(rpcResponse{"2.0", id, result, failure})
}

// sameOrigin refuses another site's page. A request with no Origin comes from a program such as curl, not a page.
func sameOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}
	parsed, err := url.Parse(origin)
	return err == nil && parsed.Host == r.Host
}

func initialize(params json.RawMessage) any {
	var asked struct {
		ProtocolVersion string `json:"protocolVersion"`
	}
	_ = json.Unmarshal(params, &asked)
	version := revisions[0]
	if slices.Contains(revisions, asked.ProtocolVersion) {
		version = asked.ProtocolVersion
	}
	return object{
		"protocolVersion": version,
		"capabilities":    object{"tools": object{}},
		"serverInfo":      object{"name": "fleet", "title": "Fleet maintenance", "version": "0.1.0"},
	}
}

func callTool(params json.RawMessage) (any, *rpcError) {
	var call struct {
		Name      string `json:"name"`
		Arguments object `json:"arguments"`
	}
	if err := json.Unmarshal(params, &call); err != nil {
		return nil, &rpcError{invalidParams, "params must hold a name and an arguments object"}
	}
	value, err := runTool(call.Name, call.Arguments)
	if errors.Is(err, errUnknownTool) {
		return nil, &rpcError{invalidParams, "Unknown tool: " + call.Name}
	}
	return toolResult(value, err), nil
}

func handleMCP(w http.ResponseWriter, r *http.Request) {
	if !sameOrigin(r) {
		http.Error(w, "origin not allowed", http.StatusForbidden)
		return
	}
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "use POST", http.StatusMethodNotAllowed)
		return
	}
	var request rpcRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody)).Decode(&request); err != nil {
		answer(w, http.StatusBadRequest, nil, nil, &rpcError{parseError, "the body is not one JSON-RPC message"})
		return
	}
	if request.JSONRPC != "2.0" || request.Method == "" {
		answer(w, http.StatusBadRequest, request.ID, nil, &rpcError{invalidRequest, "not a JSON-RPC 2.0 request"})
		return
	}
	if len(request.ID) == 0 { // A notification has no answer.
		w.WriteHeader(http.StatusAccepted)
		return
	}
	switch request.Method {
	case "initialize":
		answer(w, http.StatusOK, request.ID, initialize(request.Params), nil)
	case "ping":
		answer(w, http.StatusOK, request.ID, object{}, nil)
	case "tools/list":
		answer(w, http.StatusOK, request.ID, object{"tools": toolList}, nil)
	case "tools/call":
		result, failure := callTool(request.Params)
		answer(w, http.StatusOK, request.ID, result, failure)
	default:
		answer(w, http.StatusOK, request.ID, nil, &rpcError{methodNotFound, "Method not found: " + request.Method})
	}
}
