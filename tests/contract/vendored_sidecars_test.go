package contract

import (
	"path/filepath"
	"testing"

	"github.com/eosaios/eos/pkg/coreapi/sidecar"
)

// Check the artifacts that ship in the checkout, even when CT-01 runs on a
// different OS or EOS_TEST_CORE_MANIFEST selects a local development binary.
func TestVendoredSidecarsMatchProtocol(t *testing.T) {
	schema := loadRustSchema(t)
	expected := make([]string, 0, len(schema.Methods))
	for _, method := range schema.Methods {
		expected = append(expected, method.Name)
	}
	for _, target := range []string{
		"aarch64-apple-darwin", "x86_64-apple-darwin",
		"aarch64-unknown-linux-gnu", "x86_64-unknown-linux-gnu",
		"x86_64-pc-windows-gnu",
	} {
		t.Run(target, func(t *testing.T) {
			path := filepath.Join("..", "..", "pkg", "coreapi", "sidecar", "core", target, sidecar.DefaultManifestName)
			manifest, err := sidecar.LoadManifest(path)
			if err != nil {
				t.Fatal(err)
			}
			if manifest.Target != target || manifest.APIVersion != sidecar.DefaultAPIVersion {
				t.Fatalf("unexpected sidecar %s (%s)", manifest.Target, manifest.APIVersion)
			}
			if err := sidecar.VerifySignature(manifest, sidecar.DefaultPublicKey()); err != nil {
				t.Fatal(err)
			}
			if err := manifest.RequireFeatures(expected); err != nil {
				t.Fatal(err)
			}
			if len(manifest.Features) != len(expected) {
				t.Fatalf("signed feature count %d, schema count %d", len(manifest.Features), len(expected))
			}
			bin, err := manifest.BinaryPath(path)
			if err != nil {
				t.Fatal(err)
			}
			if err := manifest.VerifyBinary(bin); err != nil {
				t.Fatal(err)
			}
		})
	}
}
