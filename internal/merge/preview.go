package merge

import "io"

// FilePreview holds the inputs and result of a file merge.
type FilePreview struct {
	RepoPath string `json:"repo_path"`
	LivePath string `json:"live_path"`
	Repo     any    `json:"repo"`
	Live     any    `json:"live"`
	Merged   any    `json:"merged"`
}

// WritePreview emits the file pairs as one JSON array.
// JSON cannot represent non-finite TOML floats.
func WritePreview(w io.Writer, files []FilePreview) error {
	data, err := marshal(files, "")
	if err != nil {
		return err
	}
	_, err = w.Write(append(data, '\n'))
	return err
}
