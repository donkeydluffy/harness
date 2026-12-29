package toolrun

import (
	"crypto/rand"
	"fmt"
	"io/fs"
	"os"
	"path"
	"slices"
	"strings"

	"github.com/donkeydluffy/harness/internal/lang"
	"github.com/donkeydluffy/harness/internal/workspace"
)

func retireRemoved(root *os.Root, s *workspace.Snapshot) error {
	if len(s.Config.Languages) == 0 {
		return nil
	}
	records, err := fs.Glob(root.FS(), workspace.IntegrationPath("*"))
	if err != nil {
		return err
	}
	for _, p := range records {
		name, plat, ok := workspace.ParseIntegrationRecordName(path.Base(p))
		if !ok {
			return fmt.Errorf("请核对未知记录 %s", p)
		}
		if plat != "" {
			if slices.Contains(s.Config.Languages, name) && strings.TrimSpace(s.Config.Lang(name).PlatformTests[plat]) != "" {
				continue
			}
			return fmt.Errorf("请核对未知记录 %s", p)
		}
		if slices.Contains(s.Config.Languages, name) {
			continue
		}
		if _, ok := lang.PackFor(name); !ok {
			return fmt.Errorf("请核对未知记录 %s", p)
		}
		err := withRunLock(root, name, func() error {
			fresh, e := workspace.Load(s.Root, workspace.LoadOptions{})
			if e != nil {
				return e
			}
			files, e := fresh.RetiredReports(root, name, completeReport)
			if e != nil {
				return e
			}
			backup := path.Join(".harness/session", "reports-"+rand.Text())
			for _, f := range files {
				dst := path.Join(backup, f)
				if e := root.MkdirAll(path.Dir(dst), 0700); e != nil {
					return e
				}
				if e := root.Rename(f, dst); e != nil {
					return e
				}
				fmt.Fprintf(os.Stderr, "已隔离 %s，可从 %s 找回\n", f, dst)
			}
			return nil
		})
		if err != nil {
			return fmt.Errorf("请检查 %s：%w", p, err)
		}
	}
	return nil
}
