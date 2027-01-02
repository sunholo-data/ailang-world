package connector

import (
	"encoding/base64"
	"encoding/json"
	"testing"
)

func minimalValidGLBBytes() []byte {
	// Valid 12-byte glTF 2.0 binary header: magic="glTF", version=2, length=12.
	return []byte{'g', 'l', 'T', 'F', 2, 0, 0, 0, 12, 0, 0, 0}
}

func TestExtractBlenderArtifactsImageAndGLB(t *testing.T) {
	pngBytes := []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n', 0, 0, 0, 0}
	glbBytes := minimalValidGLBBytes()

	payload, err := json.Marshal(map[string]any{
		"content": []any{
			map[string]any{
				"type":     "image",
				"mimeType": "image/png",
				"data":     base64.StdEncoding.EncodeToString(pngBytes),
			},
			map[string]any{
				"type": "resource",
				"resource": map[string]any{
					"uri":      "blender://exports/hero_mesh.glb",
					"mimeType": "model/gltf-binary",
					"blob":     base64.StdEncoding.EncodeToString(glbBytes),
				},
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	arts := ExtractBlenderArtifacts(string(payload), "turntable.png")
	if len(arts) != 2 {
		t.Fatalf("got %d artifacts, want 2: %+v", len(arts), arts)
	}
	if arts[0].Name != "turntable.png" || arts[0].MimeType != "image/png" || arts[0].Kind != "render" {
		t.Fatalf("unexpected image artifact: %+v", arts[0])
	}
	if arts[1].Name != "hero_mesh.glb" || arts[1].MimeType != "model/gltf-binary" || arts[1].Kind != "model" {
		t.Fatalf("unexpected glb artifact: %+v", arts[1])
	}
}

func TestExtractBlenderArtifactsRejectsInvalidGLBMagicAndTraversal(t *testing.T) {
	// Not a glTF binary (missing "glTF" magic header) must be silently skipped.
	badGLB := base64.StdEncoding.EncodeToString([]byte("NOT_A_GLB_HEADER_DATA"))
	goodGLB := base64.StdEncoding.EncodeToString(minimalValidGLBBytes())

	payload, err := json.Marshal(map[string]any{
		"content": []any{
			map[string]any{
				"type": "resource",
				"resource": map[string]any{
					"name":     "evil.glb",
					"mimeType": "model/gltf-binary",
					"blob":     badGLB,
				},
			},
			map[string]any{
				"type": "text",
				"text": `{"output_name":"../../escape.glb","glb_base64":"` + goodGLB + `"}`,
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	arts := ExtractBlenderArtifacts(string(payload), "../bad.glb")
	if len(arts) != 1 {
		t.Fatalf("got %d artifacts, want 1 valid GLB only: %+v", len(arts), arts)
	}
	// Traversal output names must be sanitized to safe default "scene.glb" or safe basename.
	if arts[0].Name != "escape.glb" && arts[0].Name != "scene.glb" {
		t.Fatalf("unexpected sanitized name %q", arts[0].Name)
	}
	if arts[0].MimeType != "model/gltf-binary" || len(arts[0].SHA256) != 64 {
		t.Fatalf("unexpected artifact metadata: %+v", arts[0])
	}
}
