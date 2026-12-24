package config

import (
	"fmt"
	"os"
	"path/filepath"
)

// BushMask samples the rotated sprite in its world AABB, row-major, low bit first.
// A single bit per cell keeps transparent gaps without splitting one hiding zone.
type BushMask struct {
	Cols int    `json:"cols"`
	Rows int    `json:"rows"`
	Bits []byte `json:"bits"`
}

func (t *MapTemplate) loadBushMasks(dataDir string) error {
	path := filepath.Join(dataDir, "prefabs", "bush_masks", t.TemplateID+".json")
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return nil
	}
	if err := readJSON(path, &t.BushMasks); err != nil {
		return err
	}
	for id, m := range t.BushMasks {
		if id == "" || m == nil || m.Cols < 1 || m.Rows < 1 || m.Cols > 2048 || m.Rows > 2048 || len(m.Bits) != (m.Cols*m.Rows+7)/8 {
			return fmt.Errorf("%s: malformed bush mask %q", path, id)
		}
	}
	return nil
}
