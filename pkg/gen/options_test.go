package gen_test

import (
	"os"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/spf13/afero"

	"github.com/unstoppablemango/openapi2go/pkg/config"
	"github.com/unstoppablemango/openapi2go/pkg/gen"
)

var _ = Describe("Options", func() {
	var fsys afero.Fs

	BeforeEach(func() {
		fsys = afero.NewMemMapFs()
	})

	Describe("OutputWriter", func() {
		write := func(opts gen.Options) {
			w, err := opts.OutputWriter(fsys, "mypkg.zz_generated.go")
			Expect(err).NotTo(HaveOccurred())
			_, err = w.Write([]byte("package mypkg\n"))
			Expect(err).NotTo(HaveOccurred())
			Expect(w.Close()).To(Succeed())
		}

		It("writes to stdout without an output, and never closes it", func() {
			w, err := gen.Options{}.OutputWriter(fsys, "mypkg.zz_generated.go")

			Expect(err).NotTo(HaveOccurred())
			Expect(w.Close()).To(Succeed())
			_, err = os.Stdout.Stat()
			Expect(err).NotTo(HaveOccurred())
		})

		It("writes the named file into an output directory", func() {
			Expect(fsys.MkdirAll("out", 0o755)).To(Succeed())

			write(gen.Options{Output: "out"})

			Expect(afero.ReadFile(fsys, "out/mypkg.zz_generated.go")).To(Equal([]byte("package mypkg\n")))
		})

		It("writes to an output file path as given", func() {
			write(gen.Options{Output: "types.go"})

			Expect(afero.ReadFile(fsys, "types.go")).To(Equal([]byte("package mypkg\n")))
			Expect(afero.Exists(fsys, "mypkg.zz_generated.go")).To(BeFalse())
		})
	})

	Describe("ReadConfig", func() {
		It("overrides the config file's package name", func() {
			Expect(afero.WriteFile(fsys, "conf.yaml", []byte("packagename: fromfile\n"), 0o644)).To(Succeed())

			conf, err := gen.Options{Config: "conf.yaml", PackageName: "fromflag"}.ReadConfig(fsys)

			Expect(err).NotTo(HaveOccurred())
			Expect(conf.PackageName).To(Equal("fromflag"))
		})

		It("leaves the default config untouched", func() {
			conf, err := gen.Options{PackageName: "fromflag"}.ReadConfig(fsys)

			Expect(err).NotTo(HaveOccurred())
			Expect(conf.PackageName).To(Equal("fromflag"))
			Expect(config.Default.PackageName).To(BeEmpty())
		})

		It("fails on an invalid config file", func() {
			Expect(afero.WriteFile(fsys, "conf.yaml", []byte("types: [\n"), 0o644)).To(Succeed())

			_, err := gen.Options{Config: "conf.yaml"}.ReadConfig(fsys)

			Expect(err).To(HaveOccurred())
		})
	})

	Describe("ReadSpec", func() {
		It("reads the spec's title", func() {
			spec := "openapi: \"3.1.0\"\ninfo:\n  title: mypkg\n  version: \"1.0.0\"\n"
			Expect(afero.WriteFile(fsys, "spec.yaml", []byte(spec), 0o644)).To(Succeed())

			doc, err := gen.Options{Specification: "spec.yaml"}.ReadSpec(fsys)

			Expect(err).NotTo(HaveOccurred())
			Expect(doc.Info.Title).To(Equal("mypkg"))
		})

		It("fails on a missing spec", func() {
			_, err := gen.Options{Specification: "missing.yaml"}.ReadSpec(fsys)

			Expect(err).To(HaveOccurred())
		})

		It("fails on a spec that is not OpenAPI", func() {
			Expect(afero.WriteFile(fsys, "spec.yaml", []byte("not: openapi\n"), 0o644)).To(Succeed())

			_, err := gen.Options{Specification: "spec.yaml"}.ReadSpec(fsys)

			Expect(err).To(HaveOccurred())
		})
	})
})
