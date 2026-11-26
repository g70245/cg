package navigation

import (
	"errors"
	"regexp"
)

var ErrUnsupportedServer = errors.New("unsupported navigation server")

// These directory assignments are provisional client-specific knowledge.
// 1..3 come from historical tool documentation; 4..6 from operator experience.
// The directory for 6 also matched a live map observation.
var serverDirectories = map[string]string{
	"櫻之舞": "1", "卡蓮": "2", "獅子": "3",
	"露比": "4", "歌姬": "5", "雙子座": "6",
}

var serverTitlePattern = regexp.MustCompile(`\[(櫻之舞|卡蓮|獅子|露比|歌姬|雙子座)(?:\s+[IVX]+)?\]`)

// ServerDirectory recognizes a server bracket, not arbitrary title substrings.
func ServerDirectory(title string) (string, error) {
	matches := serverTitlePattern.FindAllStringSubmatch(title, -1)
	if len(matches) != 1 {
		return "", ErrUnsupportedServer
	}
	return serverDirectories[matches[0][1]], nil
}

func validServerDirectory(server string) bool {
	return len(server) == 1 && server[0] >= '1' && server[0] <= '6'
}
