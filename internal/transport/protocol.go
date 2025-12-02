package transport

import (
	"encoding/json"
	"fmt"
)

type Protocol struct{}

func NewProtocol() *Protocol {
	return &Protocol{}
}

func (p *Protocol) Decode(raw []byte) (string, json.RawMessage, error) {
	var msg map[string]json.RawMessage

	if err := json.Unmarshal(raw, &msg); err != nil {
		return "", nil, fmt.Errorf("error decoding raw: %w", err)
	}

	var event string

	if err := json.Unmarshal(msg["type"], &event); err != nil {
		return "", nil, fmt.Errorf("error decoding type: %w", err)
	}

	return event, msg["payload"], nil
}

func (p *Protocol) Encode(event string, payload any) ([]byte, error) {
	out := map[string]any{
		"type":    event,
		"payload": payload,
	}

	bytes, err := json.Marshal(out)

	if err != nil {
		return nil, err
	}

	return bytes, nil
}
