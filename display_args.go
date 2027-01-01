package main

import "strings"

// Windows SCM limits individual service arguments (MS-SCMR).
// Raw URL base64 is ASCII. Leave room for UTF-16 encoding and the terminator.
const displayChunk = 480
const maxDisplayEncoded = 16000 // 12000 bytes, unpadded base64

func splitDisplayArgs(payload string) []string {
	if len(payload) == 0 || len(payload) > maxDisplayEncoded {
		return nil
	}
	var parts []string
	for len(payload) > displayChunk {
		parts = append(parts, payload[:displayChunk])
		payload = payload[displayChunk:]
	}
	return append(parts, payload)
}

func joinDisplayArgs(parts []string) (string, bool) {
	if len(parts) == 0 || len(parts) > (maxDisplayEncoded+displayChunk-1)/displayChunk {
		return "", false
	}
	// Also accept the original single-argument format.
	if len(parts) == 1 {
		return parts[0], len(parts[0]) > 0 && len(parts[0]) <= maxDisplayEncoded
	}
	total := 0
	for i, part := range parts {
		if len(part) == 0 || len(part) > displayChunk || (i < len(parts)-1 && len(part) != displayChunk) {
			return "", false
		}
		total += len(part)
	}
	if total > maxDisplayEncoded {
		return "", false
	}
	return strings.Join(parts, ""), true
}
