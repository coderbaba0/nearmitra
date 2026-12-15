//go:build !windows

package diagnosticlog

func openFile(string, int64) (appendFile, int64, error) {
	return nil, 0, ErrUnavailable
}
