package ftp

import (
	"strings"
	"unicode"
)

// percentDecoder undoes the encodings that can hide a ".." segment. Other "%"
// sequences are left alone: "%" is legal in a file name.
var percentDecoder = strings.NewReplacer("%25", "%", "%2e", ".", "%2E", ".", "%2f", "/", "%2F", "/", "%5c", "/", "%5C", "/")

// validateRemotePath rejects empty paths, control characters (they would inject
// FTP commands) and any "..", also percent encoded. Absolute paths are allowed:
// confining the account to its directory is the server's job (chroot).
func validateRemotePath(remotePath string) error {
	if strings.TrimSpace(remotePath) == "" || strings.IndexFunc(remotePath, unicode.IsControl) >= 0 {
		return ErrInvalidRemotePath
	}
	for decoded := remotePath; ; {
		if strings.Contains(decoded, "..") {
			return ErrInvalidRemotePath
		}
		next := percentDecoder.Replace(decoded)
		if next == decoded {
			return nil
		}
		decoded = next
	}
}

// validateRemoteDir is validateRemotePath for listing, where "" means the
// current directory.
func validateRemoteDir(remoteDir string) error {
	if remoteDir == "" {
		return nil
	}
	return validateRemotePath(remoteDir)
}
