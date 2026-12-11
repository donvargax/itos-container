package disk

import (
	"io"
	"io/fs"
	"strings"

	"github.com/donvargax/itos-container/internal/engine/devrun/port"
)

// tokenBound is the most a token source may hold, as the approval's own check bounds it.
const tokenBound = 65536

// Token reads the approved claude-token source for this run: the file itself and never a link to
// one, a regular file the group and others cannot touch, of 1 to 65536 bytes, and its bytes without
// the final newlines. The approval binds the grant and not the bytes, so a token rotated at the path
// since is the one delivered. The run's own preflight has already walked the source through the
// approval's checks; this read refuses what changed since.
func (Files) Token(plan port.Plan) (string, error) {
	file, err := openToken(plan.Token)
	if err != nil {
		return "", port.ErrToken
	}
	defer func() { _ = file.Close() }()
	if !tokenSource(file.Stat()) {
		return "", port.ErrToken
	}
	return readToken(file)
}

// tokenSource is whether what was opened can be a token source: a regular file the group and
// others cannot touch, of 1 to tokenBound bytes, that could be examined at all.
func tokenSource(info fs.FileInfo, err error) bool {
	return err == nil && info.Mode().IsRegular() && info.Mode().Perm()&0o077 == 0 && info.Size() >= 1 && info.Size() <= tokenBound
}

// readToken reads the source's bytes within the bound and refuses what is not one token.
func readToken(file io.Reader) (string, error) {
	data, err := io.ReadAll(io.LimitReader(file, tokenBound+1))
	if err != nil || len(data) > tokenBound {
		return "", port.ErrToken
	}
	token := strings.TrimRight(string(data), "\n")
	if token == "" || strings.ContainsRune(token, 0) {
		return "", port.ErrToken
	}
	return token, nil
}
