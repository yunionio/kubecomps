package registry

import (
	"fmt"
)

// DefaultImageRepo is the image repository used by MirrorImage when no
// repository is specified.
const DefaultImageRepo = "registry.cn-beijing.aliyuncs.com/yunionio"

func MirrorImage(imageRepo, name string, tag string, prefix string) string {
	if imageRepo == "" {
		imageRepo = DefaultImageRepo
	}
	if tag == "" {
		tag = "latest"
	}
	name = fmt.Sprintf("%s:%s", name, tag)
	if prefix != "" {
		name = fmt.Sprintf("%s-%s", prefix, name)
	}
	return fmt.Sprintf("%s/%s", imageRepo, name)
}
