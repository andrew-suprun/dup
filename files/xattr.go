package files

import (
	"github.com/pkg/xattr"
)

const metaName = ".dup.meta."

func getMeta(path string) string {
	data, _ := xattr.Get(path, metaName)
	return string(data)
}

func setMeta(path string, value string) {
	xattr.Set(path, metaName, []byte(value))
}
