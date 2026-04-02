package odoo

import (
	"encoding/json"
	"fmt"
	"sync/atomic"
)

// RPC ID 생성용 카운터
var rpcID int64

// nextID는 원자적으로 증가하는 ID를 반환한다.
func nextID() int {
	return int(atomic.AddInt64(&rpcID, 1))
}

// RPCRequest는 Odoo JSON-RPC 요청을 나타낸다.
type RPCRequest struct {
	JSONRPC string    `json:"jsonrpc"`
	Method  string    `json:"method"`
	ID      int       `json:"id"`
	Params  RPCParams `json:"params"`
}

// RPCParams는 RPC 요청의 파라미터이다.
type RPCParams struct {
	Model  string                 `json:"model"`
	Method string                 `json:"method"`
	Args   []interface{}          `json:"args"`
	KWArgs map[string]interface{} `json:"kwargs"`
}

// RPCResponse는 Odoo JSON-RPC 응답을 나타낸다.
type RPCResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      int             `json:"id"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *RPCError       `json:"error,omitempty"`
}

// RPCError는 Odoo RPC 에러 정보를 담는다.
type RPCError struct {
	Code    int          `json:"code"`
	Message string       `json:"message"`
	Data    RPCErrorData `json:"data"`
}

// RPCErrorData는 RPC 에러의 상세 정보이다.
type RPCErrorData struct {
	Name    string `json:"name"`
	Message string `json:"message"`
	Debug   string `json:"debug"`
}

// Error는 RPCError가 error 인터페이스를 구현한다.
func (e *RPCError) Error() string {
	if e.Data.Message != "" {
		return fmt.Sprintf("odoo: %s", e.Data.Message)
	}
	return fmt.Sprintf("odoo: %s (code %d)", e.Message, e.Code)
}

// buildRPCRequest는 주어진 메서드와 파라미터로 RPC 요청을 생성한다.
func buildRPCRequest(method string, params RPCParams) RPCRequest {
	return RPCRequest{
		JSONRPC: "2.0",
		Method:  "call",
		ID:      nextID(),
		Params:  params,
	}
}
