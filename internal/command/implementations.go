package command

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/tsoniclang/gotots/internal/config"
	"github.com/tsoniclang/gotots/internal/emit/callableimplementation"
)

func implementationCommand(ctx context.Context, project config.Project, action string, stdout io.Writer) error {
	root := project.ImplementationRoot()
	if root == "" {
		return commandError("implementations", "select implementations.root")
	}
	program, err := loadProgram(ctx, project)
	if err != nil {
		return err
	}
	lock, err := callableimplementation.Author(root, project.TSGoTool(), program, callableProfile(project))
	if err != nil {
		return err
	}
	path := filepath.Join(root, callableimplementation.LockName)
	var prior callableimplementation.Lock
	if _, err := os.Stat(path); err == nil {
		prior, err = callableimplementation.ReadLock(root)
		if err != nil {
			return err
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	if err := verifyPublication(project); err != nil {
		return err
	}
	if err := describeImplementations(stdout, prior, lock); err != nil {
		return err
	}
	if action == "check" {
		return lock.Check(root)
	}
	data, err := lock.Encode()
	if err != nil {
		return err
	}
	if prior.Modules != nil {
		previous, err := prior.Encode()
		if err != nil {
			return err
		}
		if bytes.Equal(data, previous) {
			return nil
		}
	}
	file, err := os.CreateTemp(root, ".implementations-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, err = file.Write(data)
	closeErr := file.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Rename(file.Name(), path); err != nil {
		return err
	}
	_, err = fmt.Fprintf(stdout, "Updated %s. Review equivalence and run gotots build.\n", path)
	return err
}

func describeImplementations(stdout io.Writer, prior, current callableimplementation.Lock) error {
	var report strings.Builder
	previous := make(map[string]callableimplementation.CallableDocument)
	evidence := make(map[string][]byte)
	moduleEvidence := func(doc callableimplementation.Document) ([]byte, error) {
		doc.Callables = nil
		doc.SourceProgramDigest = ""
		return json.Marshal(doc)
	}
	for _, module := range prior.Modules {
		record, err := moduleEvidence(module)
		if err != nil {
			return err
		}
		evidence[module.Source] = record
		for _, entry := range module.Callables {
			previous[entry.SourceIdentity] = entry
		}
	}
	if len(prior.Modules) > 0 && prior.Modules[0].SourceProgramDigest != current.Modules[0].SourceProgramDigest {
		report.WriteString("Selected Go snapshot changed. Review dependencies even for unchanged bodies.\n")
	}
	total, unchanged := 0, 0
	for _, module := range current.Modules {
		record, err := moduleEvidence(module)
		if err != nil {
			return err
		}
		changed := !bytes.Equal(record, evidence[module.Source])
		for _, entry := range module.Callables {
			total++
			old, found := previous[entry.SourceIdentity]
			delete(previous, entry.SourceIdentity)
			var changes []string
			if !found {
				changes = append(changes, "added")
			} else {
				if old.SourceSignature != entry.SourceSignature {
					changes = append(changes, "signature")
				}
				if old.SourceBodyDigest != entry.SourceBodyDigest {
					changes = append(changes, "body")
				}
				if !slices.Equal(old.SourceDependencies, entry.SourceDependencies) {
					changes = append(changes, "dependencies")
				}
				if changed || old.Export != entry.Export || old.Variant != entry.Variant {
					changes = append(changes, "implementation")
				}
			}
			if len(changes) == 0 {
				unchanged++
				continue
			}
			fmt.Fprintf(&report, "%s: %s => %s#%s\n", strings.Join(changes, ", "), entry.SourceIdentity, module.Source, entry.Export)
		}
	}
	var removed []string
	for identity := range previous {
		removed = append(removed, identity)
	}
	slices.Sort(removed)
	for _, identity := range removed {
		fmt.Fprintf(&report, "removed: %s\n", identity)
	}
	fmt.Fprintf(&report, "%d implementations, %d unchanged, %d removed\n", total, unchanged, len(removed))
	_, err := io.WriteString(stdout, report.String())
	return err
}
