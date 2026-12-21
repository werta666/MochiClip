package animskill

import (
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

//go:embed defaults/*.md
var defaultSkillsFS embed.FS

type Skill struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Source       string `json:"source"`
	Scope        string `json:"scope"`   // web_anim | ai_video | both
	Family       string `json:"family"`  // e.g. Papercraft 立体纸艺 | Stickman 火柴人代码引擎 | Frame Atlas 画风志
	Category     string `json:"category"`
	Preview      string `json:"preview"` // e.g. /style-previews/frame-101.webp
	Description  string `json:"description"`
	Instructions string `json:"instructions"`
	FilePath     string `json:"filePath"`
	IsBuiltin    bool   `json:"isBuiltin"`
}

var safeIDRe = regexp.MustCompile(`[^a-zA-Z0-9_-]+`)

// ResolveSkillsDir returns the user-editable skills/web-anim folder on disk and ensures defaults exist.
func ResolveSkillsDir(dataDir string) (string, error) {
	dir := filepath.Join(filepath.Dir(dataDir), "skills", "web-anim")
	if cwd, err := os.Getwd(); err == nil {
		if _, statErr := os.Stat(filepath.Join(cwd, "go.mod")); statErr == nil {
			dir = filepath.Join(cwd, "skills", "web-anim")
		}
	}
	if err := SyncDefaults(dir); err != nil {
		// Fallback inside dataDir if exe directory isn't writable.
		dir = filepath.Join(dataDir, "skills", "web-anim")
		if err2 := SyncDefaults(dir); err2 != nil {
			return "", err2
		}
	}
	return dir, nil
}

// SyncDefaults copies embedded animation SKILL.md files to dir when absent,
// and refreshes legacy builtin files that are missing scope/preview metadata.
func SyncDefaults(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	entries, err := fs.ReadDir(defaultSkillsFS, "defaults")
	if err != nil {
		return err
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".md") {
			continue
		}
		dst := filepath.Join(dir, e.Name())
		if existing, statErr := os.ReadFile(dst); statErr == nil {
			txt := string(existing)
			if strings.Contains(txt, "\npreview:") && strings.Contains(txt, "\nscope:") {
				continue
			}
			// Legacy builtin file without scope/preview: refresh metadata while leaving custom files untouched.
		}
		raw, err := fs.ReadFile(defaultSkillsFS, "defaults/"+e.Name())
		if err != nil {
			return err
		}
		if err := os.WriteFile(dst, raw, 0o644); err != nil {
			return err
		}
	}
	return nil
}

func defaultIDSet() map[string]bool {
	set := make(map[string]bool)
	entries, err := fs.ReadDir(defaultSkillsFS, "defaults")
	if err != nil {
		return set
	}
	for _, e := range entries {
		id := strings.TrimSuffix(e.Name(), filepath.Ext(e.Name()))
		set[id] = true
	}
	return set
}

// List loads all animation skill markdown files from dir.
func List(dir string) ([]Skill, error) {
	if err := SyncDefaults(dir); err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	builtins := defaultIDSet()
	var out []Skill
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".md") {
			continue
		}
		fp := filepath.Join(dir, e.Name())
		raw, err := os.ReadFile(fp)
		if err != nil {
			continue
		}
		sk := ParseMarkdown(string(raw), strings.TrimSuffix(e.Name(), filepath.Ext(e.Name())))
		sk.FilePath = fp
		sk.IsBuiltin = builtins[sk.ID]
		out = append(out, sk)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].IsBuiltin != out[j].IsBuiltin {
			return out[i].IsBuiltin
		}
		return out[i].ID < out[j].ID
	})
	return out, nil
}

// Get retrieves a single animation skill by ID.
func Get(dir, id string) (*Skill, error) {
	list, err := List(dir)
	if err != nil {
		return nil, err
	}
	for _, s := range list {
		if s.ID == id {
			cp := s
			return &cp, nil
		}
	}
	return nil, fmt.Errorf("未找到动画 Skill: %s", id)
}

// Save persists a skill as a clean Markdown file with YAML frontmatter.
func Save(dir string, sk Skill) (Skill, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return sk, err
	}
	id := strings.TrimSpace(sk.ID)
	if id == "" {
		id = "custom-skill"
	}
	id = strings.Trim(safeIDRe.ReplaceAllString(strings.ToLower(id), "-"), "-")
	if id == "" {
		return sk, errors.New("Skill ID 无效")
	}
	sk.ID = id
	if strings.TrimSpace(sk.Name) == "" {
		sk.Name = id
	}
	if strings.TrimSpace(sk.Scope) == "" {
		sk.Scope = "both"
	}
	if strings.TrimSpace(sk.Category) == "" {
		sk.Category = "自定义"
	}
	fp := filepath.Join(dir, id+".md")
	content := fmt.Sprintf("---\nid: %s\nname: %s\nsource: %s\nscope: %s\nfamily: %s\ncategory: %s\npreview: %s\ndescription: %s\n---\n%s\n",
		sk.ID,
		singleLine(sk.Name),
		singleLine(sk.Source),
		singleLine(sk.Scope),
		singleLine(sk.Family),
		singleLine(sk.Category),
		singleLine(sk.Preview),
		singleLine(sk.Description),
		strings.TrimSpace(sk.Instructions),
	)
	if err := os.WriteFile(fp, []byte(content), 0o644); err != nil {
		return sk, err
	}
	sk.FilePath = fp
	sk.IsBuiltin = defaultIDSet()[sk.ID]
	return sk, nil
}

// Delete removes a skill markdown file from dir.
func Delete(dir, id string) error {
	id = strings.Trim(safeIDRe.ReplaceAllString(strings.ToLower(id), "-"), "-")
	if id == "" {
		return errors.New("Skill ID 无效")
	}
	fp := filepath.Join(dir, id+".md")
	return os.Remove(fp)
}

func ParseMarkdown(raw, fallbackID string) Skill {
	sk := Skill{
		ID:       fallbackID,
		Name:     fallbackID,
		Scope:    "both",
		Category: "动画",
	}
	norm := strings.ReplaceAll(raw, "\r\n", "\n")
	if strings.HasPrefix(norm, "---\n") {
		if end := strings.Index(norm[4:], "\n---\n"); end != -1 {
			meta := norm[4 : 4+end]
			sk.Instructions = strings.TrimSpace(norm[4+end+5:])
			for _, line := range strings.Split(meta, "\n") {
				k, v, ok := strings.Cut(line, ":")
				if !ok {
					continue
				}
				k = strings.ToLower(strings.TrimSpace(k))
				v = strings.TrimSpace(v)
				switch k {
				case "id":
					if v != "" {
						sk.ID = v
					}
				case "name":
					if v != "" {
						sk.Name = v
					}
				case "source":
					sk.Source = v
				case "scope":
					if v != "" {
						sk.Scope = strings.ToLower(v)
					}
				case "family":
					sk.Family = v
				case "category":
					if v != "" {
						sk.Category = v
					}
				case "preview":
					sk.Preview = v
				case "description":
					sk.Description = v
				}
			}
			return sk
		}
	}
	sk.Instructions = strings.TrimSpace(norm)
	return sk
}

func singleLine(s string) string {
	s = strings.ReplaceAll(s, "\r", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	return strings.TrimSpace(s)
}
