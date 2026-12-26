package jianying

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestCloneFromTemplatePlaintext(t *testing.T) {
	root := t.TempDir()
	tplDir := filepath.Join(root, "TplMaster")
	if err := os.MkdirAll(tplDir, 0o755); err != nil {
		t.Fatal(err)
	}
	tplDoc := map[string]any{
		"id":       "tpl-1",
		"duration": 5_000_000,
		"materials": map[string]any{
			"texts": []any{
				map[string]any{
					"id":      "txt-proto",
					"type":    "subtitle",
					"content": `{"text":"原模板字幕","styles":[{"range":[0,5],"size":9.0,"fill":{"color":[1,1,0]}}]}`,
				},
			},
			"audios": []any{},
			"speeds": []any{},
		},
		"tracks": []any{
			map[string]any{
				"id":   "tr-txt",
				"name": "字幕",
				"type": "text",
				"segments": []any{
					map[string]any{
						"id":               "seg-proto",
						"material_id":      "txt-proto",
						"target_timerange": map[string]any{"start": 0, "duration": 5_000_000},
						"render_index":     14000,
						"transform":        map[string]any{"x": 0.0, "y": -0.75},
					},
				},
			},
		},
	}
	b, _ := json.MarshalIndent(tplDoc, "", "  ")
	if err := os.WriteFile(filepath.Join(tplDir, "draft_content.json"), b, 0o644); err != nil {
		t.Fatal(err)
	}

	res, err := CloneFromTemplate(CloneTemplateRequest{
		TemplateDir:      tplDir,
		RootDir:          root,
		DraftName:        "Cloned_01",
		ScriptText:       "第一句钩子\n第二句核心干货\n第三句收藏引导",
		VoiceDurationSec: 9.0,
		GapMs:            180,
		Overwrite:        true,
	})
	if err != nil {
		t.Fatalf("CloneFromTemplate failed: %v", err)
	}
	if res.SubtitleCount != 3 || res.DurationSec != 9.0 {
		t.Fatalf("unexpected clone result: %+v", res)
	}
	ins, err := InspectDraft(res.DraftPath)
	if err != nil {
		t.Fatalf("InspectDraft cloned failed: %v", err)
	}
	if len(ins.Texts) != 3 || ins.Texts[0].Text != "第一句钩子" {
		t.Fatalf("cloned texts mismatch: %+v", ins.Texts)
	}
}
