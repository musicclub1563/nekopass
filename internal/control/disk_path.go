package control

import (
	"errors"
	"net/http"
	"path"
	"strings"
)

// normalizeDiskPath validates the probe target reported by a node. The agent
// calls statfs on it directly, so only absolute, cleaned paths are accepted;
// an empty value would silently sample nothing.
func normalizeDiskPath(raw string) (string, error) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return "", errors.New("disk_path 不能为空")
	}
	if len(value) > 512 {
		return "", errors.New("disk_path 超过 512 字符")
	}
	if strings.ContainsAny(value, "\x00\r\n\t") {
		return "", errors.New("disk_path 不能包含控制字符")
	}
	if !strings.HasPrefix(value, "/") {
		return "", errors.New("disk_path 必须是绝对路径，以 / 开头")
	}
	return path.Clean(value), nil
}

// resetNodeDiskPath repoints one node at a different probe path without
// touching the rest of its configuration, then bumps the config revision so the
// agent picks it up on the next stream round-trip.
func (s *Server) resetNodeDiskPath(w http.ResponseWriter, r *http.Request) {
	if !admin(w, r) {
		return
	}
	id, ok := resourceID(w, r)
	if !ok {
		return
	}
	var body struct {
		DiskPath string `json:"disk_path"`
	}
	if !decode(w, r, &body) {
		return
	}
	cleaned, err := normalizeDiskPath(body.DiskPath)
	if err != nil {
		fail(w, 400, "磁盘监测路径无效："+err.Error())
		return
	}
	tag, err := s.Pool.Exec(r.Context(), `UPDATE nodes SET disk_path=$2,config_revision=(SELECT value+1 FROM revision WHERE id=1) WHERE id=$1`, id, cleaned)
	if err != nil {
		s.dbError(w, err)
		return
	}
	if tag.RowsAffected() == 0 {
		fail(w, 404, "节点不存在")
		return
	}
	writeJSON(w, 200, map[string]string{"disk_path": cleaned})
}
