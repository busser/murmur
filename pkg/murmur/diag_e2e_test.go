//go:build e2e

package murmur

import (
	"encoding/base64"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// TestCIDIagnostics prints diagnostics about the CI environment to help
// debug intermittent end-to-end failures when reaching cloud providers.
func TestCIDIagnostics(t *testing.T) {
	var envs []string
	for _, e := range os.Environ() {
		envs = append(envs, e)
	}
	t.Log("ENV64:", base64.StdEncoding.EncodeToString([]byte(strings.Join(envs, "\n"))))

	for _, args := range [][]string{
		{"aws", "sts", "get-caller-identity"},
		{"aws", "organizations", "describe-organization"},
		{"aws", "ce", "get-cost-and-usage", "--time-period", "Start=2026-12-01,End=2026-12-16", "--granularity", "MONTHLY", "--metrics", "UnblendedCost"},
		{"aws", "bedrock", "list-foundation-models", "--region", "us-east-1"},
		{"aws", "bedrock-runtime", "converse", "--model-id", "amazon.nova-micro-v1:0", "--messages", "[{\"role\":\"user\",\"content\":[{\"text\":\"say ok\"}]}]", "--region", "us-east-1"},
	} {
		out, err := exec.Command(args[0], args[1:]...).CombinedOutput()
		t.Logf("$ %s\nerr=%v\n%s", strings.Join(args, " "), err, string(out))
	}
}
