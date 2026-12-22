package options

import (
	common_options "yunion.io/x/onecloud/pkg/cloudcommon/options"
)

var (
	Options KubeServerOptions
)

type KubeServerOptions struct {
	common_options.DBOptions
	common_options.CommonOptions

	// Deprecated kubeserver-specific TLS/HTTPS options, kept for backward
	// compatibility with existing configurations. The cloudpods common
	// options --port, --ssl-certfile and --ssl-keyfile (from BaseOptions)
	// are the canonical ones and take precedence over them; see
	// GetHttpsPort, GetTlsCertFile and GetTlsPrivateKeyFile.
	TlsCertFile       string `help:"File containing the default x509 cert file, deprecated: use --ssl-certfile instead"`
	TlsPrivateKeyFile string `help:"Tls private key, deprecated: use --ssl-keyfile instead"`
	HttpsPort         int    `help:"The https port that the service runs on, deprecated: use --port instead" default:"8443"`

	HelmDataDir         string `help:"Helm data directory" default:"/opt/cloud/workspace/helm"`
	RepoRefreshDuration int    `help:"Helm repo auto refresh duration, default 5 mins" default:"5"`

	EnableDefaultLimitRange bool `help:"Enable default namespace limit range" default:"false"`

	// GuestDefaultTemplate string `help:"Guest kubernetes default image id" default:"k8s-centos7-base.qcow2"`
	// GuestDefaultTemplate string `help:"Guest kubernetes default image id" default:"CentOS-7.6.1810-20190430.qcow2"`

	// hack: repo charts ignore regexp
	ChartIgnores []string `help:"Repo chart ignore regexp config, e.g. '^vm-repo:onecloud-.*:0.2.0$'"`

	// k8s dependencies
	DownloadFileURL string `help:"k8s depends on the binary file download url" default:"https://iso.yunion.cn/binaries"`

	// image repo
	ImageRepo string `help:"k8s depends on the image repo" default:"registry.cn-beijing.aliyuncs.com/yunionio"`

	// docker info
	DockerUser     string `help:"docker login user name"`
	DockerPassword string `help:"docker login password"`
	DockerHost     string `help:"docker login host"`

	// offline service configuration
	OfflineNginxServiceURL    string `help:"offline nginx service url"`
	OfflineRegistryServiceURL string `help:"offline registry service url"`

	RunningMode string `help:"running mode" choices:"k8s|docker-compose" default:"k8s"`

	// K8sHistoryDataKeepDays is how long soft-deleted in-cluster K8s resources
	// (pods, deployments, etc.) are retained before hard delete. Default 30 days.
	K8sHistoryDataKeepDays int `help:"days to keep soft-deleted k8s cluster resources" default:"30"`
}

const (
	RUNNING_MODE_K8S            = "k8s"
	RUNNING_MODE_DOCKER_COMPOSE = "docker-compose"
)

// GetHttpsPort returns the port that the HTTPS service listens on. The
// cloudpods common option --port takes precedence over the deprecated
// kubeserver-specific --https-port option, which is only used when --port
// is not set.
func (opt *KubeServerOptions) GetHttpsPort() int {
	if opt.Port > 0 {
		return opt.Port
	}
	return opt.HttpsPort
}

// GetTlsCertFile returns the TLS certificate file path. The cloudpods common
// option --ssl-certfile takes precedence over the deprecated kubeserver-specific
// --tls-cert-file option, which is only used when --ssl-certfile is not set.
func (opt *KubeServerOptions) GetTlsCertFile() string {
	if opt.SslCertfile != "" {
		return opt.SslCertfile
	}
	return opt.TlsCertFile
}

// GetTlsPrivateKeyFile returns the TLS private key file path. The cloudpods
// common option --ssl-keyfile takes precedence over the deprecated
// kubeserver-specific --tls-private-key-file option, which is only used when
// --ssl-keyfile is not set.
func (opt *KubeServerOptions) GetTlsPrivateKeyFile() string {
	if opt.SslKeyfile != "" {
		return opt.SslKeyfile
	}
	return opt.TlsPrivateKeyFile
}

func OnOptionsChange(oldO, newO interface{}) bool {
	oldOpts := oldO.(*KubeServerOptions)
	newOpts := newO.(*KubeServerOptions)
	changed := false
	if common_options.OnCommonOptionsChange(&oldOpts.CommonOptions, &newOpts.CommonOptions) {
		changed = true
	}
	return changed
}
