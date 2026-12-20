package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"google.golang.org/genai"
)

// A tool = description + string args (all required) + the function that runs it.
type tool struct {
	desc string
	args map[string]string // arg name -> description
	run  func(a map[string]string) (string, error)
}

const pathDesc = "Path relative to the project root, like src/index.ts. Use . for the root."

var registry = map[string]tool{
	"read_file": {"Read a text file from the project.", map[string]string{"path": pathDesc},
		func(a map[string]string) (string, error) {
			data, err := os.ReadFile(a["path"])
			return string(data), err
		}},
	"list_files": {"List the files and folders in a project directory (folders end with /).", map[string]string{"path": pathDesc},
		func(a map[string]string) (string, error) {
			entries, err := os.ReadDir(a["path"])
			names := make([]string, len(entries))
			for i, e := range entries {
				names[i] = e.Name()
				if e.IsDir() {
					names[i] += "/"
				}
			}
			return strings.Join(names, "\n"), err
		}},
	"write_file": {"Create a file, or overwrite it if it exists. Parent folders are created.", map[string]string{"path": pathDesc, "content": "Full file content"},
		func(a map[string]string) (string, error) {
			if err := os.MkdirAll(filepath.Dir(a["path"]), 0o755); err != nil {
				return "", err
			}
			return "written", os.WriteFile(a["path"], []byte(a["content"]), 0o644)
		}},
	"delete_file": {"Delete one file, or one empty folder. Never recursive: delete a folder's files first.", map[string]string{"path": pathDesc},
		func(a map[string]string) (string, error) {
			return "deleted", os.Remove(a["path"]) // ponytail: os.Remove, not RemoveAll, so a folder can't vanish in one call
		}},
}

// tools is what the model sees, built from the registry.
var tools = func() []*genai.Tool {
	var decls []*genai.FunctionDeclaration
	for name, t := range registry {
		props, required := map[string]*genai.Schema{}, []string{}
		for k, d := range t.args {
			props[k] = &genai.Schema{Type: genai.TypeString, Description: d}
			required = append(required, k)
		}
		decls = append(decls, &genai.FunctionDeclaration{Name: name, Description: t.desc,
			Parameters: &genai.Schema{Type: genai.TypeObject, Properties: props, Required: required}})
	}
	return []*genai.Tool{{FunctionDeclarations: decls}}
}()

func runTool(name string, args map[string]any) (string, error) {
	t, ok := registry[name]
	if !ok {
		return "", fmt.Errorf("no tool called %s", name)
	}
	a := map[string]string{}
	for k := range t.args {
		a[k], _ = args[k].(string)
	}
	if !filepath.IsLocal(a["path"]) { // no absolute paths or ../ escapes (symlinks not checked)
		return "", fmt.Errorf("path must stay inside the project: %q", a["path"])
	}
	return t.run(a)
}

// Every call gets exactly one response, all in ONE user message.
// An error goes back as a result too: the model can recover from an error it can see.
func runTools(calls []*genai.FunctionCall, paused bool) *genai.Content {
	var parts []*genai.Part
	for _, c := range calls {
		fmt.Printf("  ↳ %s %v\n", c.Name, c.Args)
		var out string

		err := gate(c.Name, c.Args)
		if paused {
			err = errors.New("budget reached, task paused")
		}
		if err == nil {
			out, err = runTool(c.Name, c.Args)
			out = fit(out)
		}

		resp := map[string]any{"output": out}
		if err != nil {
			resp = map[string]any{"error": err.Error()}
		}
		parts = append(parts, genai.NewPartFromFunctionResponse(c.Name, resp))
	}
	return genai.NewContentFromParts(parts, genai.RoleUser)
}
