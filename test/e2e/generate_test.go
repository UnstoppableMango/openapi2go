package e2e_test

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/gexec"
)

var _ = Describe("Generate", func() {
	var expected string

	BeforeEach(func() {
		data, err := fs.ReadFile(testdata, "testdata/petstore.go")
		Expect(err).NotTo(HaveOccurred())
		expected = string(data)
	})

	run := func(args ...string) *gexec.Session {
		cmd := exec.Command(cmdPath, append([]string{petstoreSpecPath, "--package-name", "petstore"}, args...)...)
		ses, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
		Expect(err).NotTo(HaveOccurred())
		Eventually(ses, "5s").Should(gexec.Exit(0))
		return ses
	}

	It("writes to stdout without --output", func() {
		ses := run()

		Expect(string(ses.Out.Contents())).To(Equal(expected))
	})

	It("names the file after the package inside an --output directory", func() {
		outdir := GinkgoT().TempDir()

		run("--output", outdir)

		actual, err := os.ReadFile(filepath.Join(outdir, "petstore.zz_generated.go"))
		Expect(err).NotTo(HaveOccurred())
		Expect(string(actual)).To(Equal(expected))
	})

	It("writes to an --output file path as given", func() {
		out := filepath.Join(GinkgoT().TempDir(), "types.go")

		run("--output", out)

		actual, err := os.ReadFile(out)
		Expect(err).NotTo(HaveOccurred())
		Expect(string(actual)).To(Equal(expected))
	})
})
