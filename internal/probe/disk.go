package probe

import (
	"errors"
	"strings"
)

// maxDiskIssueLength bounds the reported disk error so a single sample cannot
// grow the stored probe JSON.
const maxDiskIssueLength = 200

// diskIssue renders a single-line probe error that always names the configured
// path, so the panel can show why disk sampling failed instead of "no samples".
func diskIssue(path string, err error) string {
	detail := err.Error()
	if !strings.Contains(detail, path) {
		detail = path + ": " + detail
	}
	detail = strings.NewReplacer("\r", " ", "\n", " ", "\x00", " ").Replace(detail)
	if len(detail) > maxDiskIssueLength {
		detail = detail[:maxDiskIssueLength]
	}
	return strings.TrimSpace(detail)
}

// errEmptyStatfs reports a mounted path whose statfs returns no usable capacity.
var errEmptyStatfs = errors.New("statfs 未返回可用容量")

// errBadDiskCounters reports an unparsable /sys/block entry.
var errBadDiskCounters = errors.New("磁盘统计内容无法解析")
