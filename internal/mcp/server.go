package mcp

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"strings"
)

type Handler interface {
	ListTools() ([]Tool, error)
	CallTool(name string, arguments map[string]any) (ToolCallResult, error)
}

type Server struct {
	r        *bufio.Reader
	w        *bufio.Writer
	handler  Handler
	version  string
	name     string
	protocol string
}

func NewServer(r io.Reader, w io.Writer, handler Handler) *Server {
	return &Server{
		r:        bufio.NewReader(r),
		w:        bufio.NewWriter(w),
		handler:  handler,
		name:     "swagger-mcp",
		version:  "0.1.0",
		protocol: "2024-11-05",
	}
}

func (s *Server) Serve() error {
	for {
		msg, err := readMessage(s.r)
		if err != nil {
			if err == io.EOF {
				return nil
			}
			return err
		}
		var req Request
		if err := json.Unmarshal(msg, &req); err != nil {
			s.writeError(nil, -32700, "invalid json")
			continue
		}
		if req.Method == "" {
			s.writeError(req.ID, -32600, "missing method")
			continue
		}
		if req.ID == nil {
			continue
		}
		if err := s.handleRequest(req); err != nil {
			log.Printf("handle request error: %v", err)
		}
	}
}

func (s *Server) handleRequest(req Request) error {
	switch req.Method {
	case "initialize":
		result := InitializeResult{
			ProtocolVersion: s.protocol,
			ServerInfo: ServerInfo{
				Name:    s.name,
				Version: s.version,
			},
			Capabilities: Capabilities{
				Tools: ToolCapability{ListChanged: false},
			},
		}
		return s.writeResult(req.ID, result)
	case "tools/list":
		tools, err := s.handler.ListTools()
		if err != nil {
			return s.writeError(req.ID, -32000, err.Error())
		}
		return s.writeResult(req.ID, ToolListResult{Tools: tools})
	case "tools/call":
		var params ToolCallParams
		if err := json.Unmarshal(req.Params, &params); err != nil {
			return s.writeError(req.ID, -32602, "invalid params")
		}
		result, err := s.handler.CallTool(params.Name, params.Arguments)
		if err != nil {
			return s.writeError(req.ID, -32000, err.Error())
		}
		return s.writeResult(req.ID, result)
	case "ping":
		return s.writeResult(req.ID, map[string]any{})
	default:
		return s.writeError(req.ID, -32601, "method not found")
	}
}

func readMessage(r *bufio.Reader) ([]byte, error) {
	contentLength := 0
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return nil, err
		}
		line = strings.TrimRight(line, "\r\n")
		if line == "" {
			break
		}
		if strings.HasPrefix(strings.ToLower(line), "content-length:") {
			_, err := fmt.Sscanf(line, "Content-Length: %d", &contentLength)
			if err != nil {
				_, err = fmt.Sscanf(line, "content-length: %d", &contentLength)
				if err != nil {
					return nil, fmt.Errorf("invalid content-length: %w", err)
				}
			}
		}
	}
	if contentLength == 0 {
		return nil, io.EOF
	}
	msg := make([]byte, contentLength)
	_, err := io.ReadFull(r, msg)
	return msg, err
}

func (s *Server) writeResult(id *json.RawMessage, result any) error {
	resp := Response{
		JSONRPC: "2.0",
		ID:      id,
		Result:  result,
	}
	return s.writeResponse(resp)
}

func (s *Server) writeError(id *json.RawMessage, code int, message string) error {
	resp := Response{
		JSONRPC: "2.0",
		ID:      id,
		Error: &Error{
			Code:    code,
			Message: message,
		},
	}
	return s.writeResponse(resp)
}

func (s *Server) writeResponse(resp Response) error {
	payload, err := json.Marshal(resp)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(s.w, "Content-Length: %d\r\n\r\n", len(payload)); err != nil {
		return err
	}
	if _, err := s.w.Write(payload); err != nil {
		return err
	}
	if err := s.w.Flush(); err != nil {
		return err
	}
	return nil
}
