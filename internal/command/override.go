package command

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/tsoniclang/gotots/internal/config"
	"github.com/tsoniclang/gotots/internal/emit/callableimplementation"
	"github.com/tsoniclang/gotots/internal/output"
)

type overrideRequest struct {
	from   *string
	kernel *bool
	body   callableimplementation.BodySelection
}

func (request *overrideRequest) bind(flags *flag.FlagSet) {
	flags.Var(newStringValue(&request.from), "from", "selected Go import path")
	flags.Var(newBoolValue(&request.kernel), "kernel", "select the generic kernel ABI")
	flags.Func("uses", "source dependency in the selected package", func(name string) error {
		request.body.Dependencies = append(request.body.Dependencies, name)
		return nil
	})
}

func (request *overrideRequest) parse(args []string) error {
	if len(args) != 2 {
		return commandError("override", "expected Name[=export] or Type.Method[=export] and implementations/file.ts")
	}
	if request.from != nil {
		if *request.from == "" {
			return commandError("override", "empty package selection")
		}
		request.body.Package = *request.from
	}
	name, export, renamed := strings.Cut(args[0], "=")
	if !renamed {
		export = name[strings.LastIndexByte(name, '.')+1:]
	}
	if name == "" || export == "" || strings.Contains(export, "=") {
		return commandError("override", "expected one declaration and a nonempty export")
	}
	request.body.Name = name
	request.body.Export = export
	request.body.Variant = callableimplementation.VariantSource
	if request.kernel != nil && *request.kernel {
		request.body.Variant = callableimplementation.VariantKernel
	}
	target, err := output.CallableImplementationPath(filepath.ToSlash(args[1]))
	if err != nil {
		return commandError("override", err.Error())
	}
	request.body.Output = target
	return nil
}

func (request *overrideRequest) write(ctx context.Context, project config.Project, stdout io.Writer) error {
	root := filepath.Dir(project.ConfigPath())
	source := filepath.Join(root, filepath.FromSlash(request.body.Output))
	info, err := os.Stat(source)
	if err != nil {
		return commandError("read override source", err.Error())
	}
	if !info.Mode().IsRegular() {
		return commandError("read override source", "expected a TypeScript file")
	}
	program, err := loadProgram(ctx, project)
	if err != nil {
		return err
	}
	document, err := callableimplementation.Author(program, callableProfile(project), request.body)
	if err != nil {
		return err
	}
	payload, err := json.MarshalIndent(document, "", "  ")
	if err != nil {
		return commandError("encode override", err.Error())
	}
	if err := verifyPublication(project); err != nil {
		return err
	}
	relative := strings.TrimSuffix(request.body.Output, ".ts") + ".json"
	if err := writeExclusive(filepath.Join(root, filepath.FromSlash(relative)), append(payload, '\n')); err != nil {
		return commandError("write override contract", err.Error())
	}
	_, err = fmt.Fprintf(stdout, "Created %s. Review exact equivalence, then add %q to implementations.callables and run gotots build.\n", relative, relative)
	return err
}
