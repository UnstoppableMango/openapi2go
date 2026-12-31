package gen

import (
	"io"
	"os"
	"path/filepath"

	"charm.land/log/v2"
	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"
	"github.com/spf13/afero"
	"github.com/unstoppablemango/openapi2go/pkg/config"
	"github.com/unstoppablemango/openapi2go/pkg/openapi"
)

type Options struct {
	Config        string
	Output        string
	PackageName   string
	Specification string
}

// OutputWriter opens where a generated file named name goes: stdout when
// Output is empty, name inside Output when it is a directory, else Output.
func (o Options) OutputWriter(fsys afero.Fs, name string) (io.WriteCloser, error) {
	if len(o.Output) == 0 {
		return nopCloser{os.Stdout}, nil
	}

	out := o.Output
	if info, err := fsys.Stat(out); err == nil && info.IsDir() {
		out = filepath.Join(out, filepath.Base(name))
	}

	log.Info("Writing", "out", out)
	return fsys.Create(out)
}

func (o Options) ReadConfig(fs afero.Fs) (*config.Config, error) {
	config, err := config.ReadFile(fs, o.Config)
	if err != nil {
		return nil, err
	}
	if len(o.PackageName) > 0 {
		config.PackageName = o.PackageName
	}

	return config, nil
}

func (o Options) ReadSpec(fsys afero.Fs) (v3.Document, error) {
	spec, err := afero.ReadFile(fsys, o.Specification)
	if err != nil {
		return v3.Document{}, err
	}

	return openapi.ParseDocument(spec)
}

type nopCloser struct{ io.Writer }

func (nopCloser) Close() error { return nil }
