package connector

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
)

const (
	// MaxBlenderArtifactBytes caps a single captured Blender render or GLB export (25 MiB).
	MaxBlenderArtifactBytes = 25 << 20
	// MaxBlenderCaptureArtifacts caps the number of creative artifacts captured per call.
	MaxBlenderCaptureArtifacts = 8
)

var glbMagicHeader = []byte{'g', 'l', 'T', 'F'}

// ExtractBlenderArtifacts extracts validated image renders (.png/.jpg/.webp) and
// glTF binary 3D models (.glb, verified by the 4-byte "glTF" magic header) from a
// Blender MCP tools/call JSON payload for persistence into world/app-run/v1.
// preferredName, when non-empty and safe with a matching extension, names the primary artifact.
func ExtractBlenderArtifacts(raw string, preferredName string) []CapturedArtifact {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || trimmed[0] != '{' {
		return nil
	}
	var parsed map[string]any
	if err := json.Unmarshal([]byte(trimmed), &parsed); err != nil {
		return nil
	}

	var out []CapturedArtifact
	seenSHA := map[string]bool{}
	usedNames := map[string]bool{}

	safePreferred := sanitizeBlenderArtifactFilename(preferredName)
	prefExt := strings.ToLower(filepath.Ext(safePreferred))

	addUnique := func(baseName, kind, mimeType string, data []byte) {
		if len(out) >= MaxBlenderCaptureArtifacts || len(data) == 0 || len(data) > MaxBlenderArtifactBytes {
			return
		}
		sum := sha256.Sum256(data)
		shaHex := hex.EncodeToString(sum[:])
		if seenSHA[shaHex] {
			return
		}
		finalName := baseName
		if usedNames[finalName] {
			ext := filepath.Ext(baseName)
			stem := strings.TrimSuffix(baseName, ext)
			for i := 2; i <= MaxBlenderCaptureArtifacts+2; i++ {
				cand := fmt.Sprintf("%s-%d%s", stem, i, ext)
				if !usedNames[cand] {
					finalName = cand
					break
				}
			}
		}
		if usedNames[finalName] {
			return
		}
		seenSHA[shaHex] = true
		usedNames[finalName] = true
		out = append(out, CapturedArtifact{
			Name:     finalName,
			Kind:     kind,
			MimeType: mimeType,
			Bytes:    int64(len(data)),
			SHA256:   shaHex,
			Data:     data,
		})
	}

	// 1. Extract inline MCP image blocks (.png, .jpg, .webp).
	imgs := ExtractAllMCPImageArtifacts(trimmed)
	for i, img := range imgs {
		ext := strings.ToLower(filepath.Ext(img.Name))
		name := "render" + ext
		if i == 0 && safePreferred != "" && prefExt == ext {
			name = safePreferred
		} else if i > 0 {
			name = fmt.Sprintf("render-%d%s", i+1, ext)
		}
		addUnique(name, "render", img.MimeType, img.Data)
	}

	// 2. Extract inline MCP resource blocks with model/gltf-binary (.glb) or images.
	if blocks, ok := parsed["content"].([]any); ok {
		for _, b := range blocks {
			if len(out) >= MaxBlenderCaptureArtifacts {
				break
			}
			bm, ok := b.(map[string]any)
			if !ok {
				continue
			}
			switch bm["type"] {
			case "resource":
				res, ok := bm["resource"].(map[string]any)
				if !ok {
					continue
				}
				mimeStr := strings.ToLower(strings.TrimSpace(firstStringField(res, "mimeType", "mime_type")))
				blobStr, _ := res["blob"].(string)
				if mimeStr == "model/gltf-binary" && blobStr != "" {
					if data, ok := decodeValidatedGLB(blobStr); ok {
						name := chooseGLBArtifactName(firstStringField(res, "name", "filename", "uri"), safePreferred)
						addUnique(name, "model", "model/gltf-binary", data)
					}
				}
			case "text":
				txt, _ := bm["text"].(string)
				extractGLBFromJSONText(txt, safePreferred, addUnique)
			}
		}
	}

	// 3. Also inspect top-level structured JSON fields if returned directly.
	if glbB64, ok := parsed["glb_base64"].(string); ok && glbB64 != "" {
		if data, ok := decodeValidatedGLB(glbB64); ok {
			name := chooseGLBArtifactName(firstStringField(parsed, "output_name", "filename", "name"), safePreferred)
			addUnique(name, "model", "model/gltf-binary", data)
		}
	}

	return out
}

func extractGLBFromJSONText(txt, safePreferred string, add func(name, kind, mimeType string, data []byte)) {
	trimmed := strings.TrimSpace(txt)
	if trimmed == "" || trimmed[0] != '{' {
		return
	}
	var obj map[string]any
	if err := json.Unmarshal([]byte(trimmed), &obj); err != nil {
		return
	}
	glbB64, _ := obj["glb_base64"].(string)
	if glbB64 == "" {
		return
	}
	if data, ok := decodeValidatedGLB(glbB64); ok {
		name := chooseGLBArtifactName(firstStringField(obj, "output_name", "filename", "name"), safePreferred)
		add(name, "model", "model/gltf-binary", data)
	}
}

func decodeValidatedGLB(b64 string) ([]byte, bool) {
	clean := strings.Map(func(r rune) rune {
		if r == ' ' || r == '\n' || r == '\r' || r == '\t' {
			return -1
		}
		return r
	}, b64)
	if clean == "" || len(clean) > MaxBlenderArtifactBytes*4/3+4 {
		return nil, false
	}
	decoded, err := base64.StdEncoding.DecodeString(clean)
	if err != nil || len(decoded) < 12 || len(decoded) > MaxBlenderArtifactBytes {
		return nil, false
	}
	// glTF 2.0 binary container header starts with ASCII "glTF" (0x46546C67 little-endian).
	if !bytes.Equal(decoded[:4], glbMagicHeader) {
		return nil, false
	}
	return decoded, true
}

func chooseGLBArtifactName(rawCandidate, safePreferred string) string {
	if rawCandidate != "" {
		// Handle URIs like file:///tmp/scene.glb or blender://scene.glb by taking basename.
		base := rawCandidate
		if idx := strings.LastIndexAny(base, `/\`); idx >= 0 {
			base = base[idx+1:]
		}
		if safe := sanitizeBlenderArtifactFilename(base); safe != "" && strings.HasSuffix(safe, ".glb") {
			return safe
		}
	}
	if safePreferred != "" && strings.HasSuffix(safePreferred, ".glb") {
		return safePreferred
	}
	return "scene.glb"
}

func sanitizeBlenderArtifactFilename(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	if len(s) < 5 || len(s) > 96 {
		return ""
	}
	if strings.HasPrefix(s, ".") || strings.HasPrefix(s, "-") || strings.Contains(s, "..") || strings.ContainsAny(s, `/\ ;'"`+"`$|<>&") {
		return ""
	}
	switch filepath.Ext(s) {
	case ".png", ".jpg", ".webp", ".glb":
		return s
	default:
		return ""
	}
}

func firstStringField(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if v, ok := m[k].(string); ok && strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}
