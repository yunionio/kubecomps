package options

import (
	"os"
	"path/filepath"
	"testing"

	common_options "yunion.io/x/onecloud/pkg/cloudcommon/options"
)

func writeConfFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "kubeserver.conf")
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("write conf file: %v", err)
	}
	return path
}

func parseConf(t *testing.T, content string) *KubeServerOptions {
	t.Helper()
	confPath := writeConfFile(t, content)
	opt := &KubeServerOptions{}
	common_options.ParseOptions(opt, []string{"kubeserver", "--config", confPath}, "kubeserver.conf", "k8s")
	return opt
}

// TestParseOptionsCloudpodsCommonParams verifies that the cloudpods common
// options --port, --ssl-certfile, --ssl-keyfile and --ssl-ca-certs are picked
// up from the config file and returned by the resolution methods.
func TestParseOptionsCloudpodsCommonParams(t *testing.T) {
	opt := parseConf(t, `
port: 30442
enable_ssl: true
ssl_certfile: /etc/yunion/pki/service.crt
ssl_keyfile: /etc/yunion/pki/service.key
ssl_ca_certs: /etc/yunion/pki/ca.crt
`)
	if got := opt.GetHttpsPort(); got != 30442 {
		t.Errorf("GetHttpsPort() = %d, want 30442", got)
	}
	if got := opt.GetTlsCertFile(); got != "/etc/yunion/pki/service.crt" {
		t.Errorf("GetTlsCertFile() = %q, want %q", got, "/etc/yunion/pki/service.crt")
	}
	if got := opt.GetTlsPrivateKeyFile(); got != "/etc/yunion/pki/service.key" {
		t.Errorf("GetTlsPrivateKeyFile() = %q, want %q", got, "/etc/yunion/pki/service.key")
	}
	if got := opt.SslCaCerts; got != "/etc/yunion/pki/ca.crt" {
		t.Errorf("SslCaCerts = %q, want %q", got, "/etc/yunion/pki/ca.crt")
	}
}

// TestParseOptionsDeprecatedParams verifies backward compatibility: configs
// using the deprecated kubeserver-specific options --https-port,
// --tls-cert-file and --tls-private-key-file keep working.
func TestParseOptionsDeprecatedParams(t *testing.T) {
	opt := parseConf(t, `
https_port: 9443
tls_cert_file: /etc/yunion/tls.crt
tls_private_key_file: /etc/yunion/tls.key
`)
	if got := opt.GetHttpsPort(); got != 9443 {
		t.Errorf("GetHttpsPort() = %d, want 9443", got)
	}
	if got := opt.GetTlsCertFile(); got != "/etc/yunion/tls.crt" {
		t.Errorf("GetTlsCertFile() = %q, want %q", got, "/etc/yunion/tls.crt")
	}
	if got := opt.GetTlsPrivateKeyFile(); got != "/etc/yunion/tls.key" {
		t.Errorf("GetTlsPrivateKeyFile() = %q, want %q", got, "/etc/yunion/tls.key")
	}
}

// TestParseOptionsParamsPrecedence verifies that the cloudpods common options
// take precedence over the deprecated kubeserver-specific ones when both are
// present in the config file.
func TestParseOptionsParamsPrecedence(t *testing.T) {
	opt := parseConf(t, `
port: 30442
https_port: 9443
ssl_certfile: /etc/yunion/pki/service.crt
tls_cert_file: /etc/yunion/tls.crt
ssl_keyfile: /etc/yunion/pki/service.key
tls_private_key_file: /etc/yunion/tls.key
`)
	if got := opt.GetHttpsPort(); got != 30442 {
		t.Errorf("GetHttpsPort() = %d, want 30442", got)
	}
	if got := opt.GetTlsCertFile(); got != "/etc/yunion/pki/service.crt" {
		t.Errorf("GetTlsCertFile() = %q, want %q", got, "/etc/yunion/pki/service.crt")
	}
	if got := opt.GetTlsPrivateKeyFile(); got != "/etc/yunion/pki/service.key" {
		t.Errorf("GetTlsPrivateKeyFile() = %q, want %q", got, "/etc/yunion/pki/service.key")
	}
}
