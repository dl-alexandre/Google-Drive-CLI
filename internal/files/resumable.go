package files

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/dl-alexandre/gdrv/internal/types"
	"github.com/dl-alexandre/gdrv/internal/utils"
)

type downloadResumeState struct {
	FileID       string `json:"fileId"`
	Size         int64  `json:"size"`
	MD5Checksum  string `json:"md5Checksum"`
	ModifiedTime string `json:"modifiedTime"`
}

func (m *Manager) downloadBlobResumable(ctx context.Context, reqCtx *types.RequestContext, fileID, outputPath string, file *types.DriveFile, quiet bool) error {
	partPath := outputPath + ".gdrv-partial"
	statePath := partPath + ".json"
	wantState := downloadResumeState{
		FileID:       file.ID,
		Size:         file.Size,
		MD5Checksum:  file.MD5Checksum,
		ModifiedTime: file.ModifiedTime,
	}

	state, err := readDownloadResumeState(statePath)
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("could not read download resume state: %w", err)
	}
	if err == nil && state != wantState {
		if err := os.Remove(partPath); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("could not discard stale partial download: %w", err)
		}
		if err := os.Remove(statePath); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("could not discard stale resume state: %w", err)
		}
		err = os.ErrNotExist
	}

	if os.IsNotExist(err) {
		partial, createErr := os.OpenFile(partPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if createErr != nil {
			return fmt.Errorf("could not create partial download %q: %w", partPath, createErr)
		}
		if closeErr := partial.Close(); closeErr != nil {
			return closeErr
		}
		if writeErr := writeDownloadResumeState(statePath, wantState); writeErr != nil {
			_ = os.Remove(partPath)
			return writeErr
		}
	}

	info, err := os.Lstat(partPath)
	if os.IsNotExist(err) {
		partial, createErr := os.OpenFile(partPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if createErr != nil {
			return fmt.Errorf("could not create missing partial download: %w", createErr)
		}
		if closeErr := partial.Close(); closeErr != nil {
			return closeErr
		}
		info, err = os.Lstat(partPath)
	}
	if err != nil {
		return fmt.Errorf("could not inspect partial download: %w", err)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("partial download path is not a regular file: %s", partPath)
	}
	offset := info.Size()
	if offset > file.Size {
		partial, err := os.OpenFile(partPath, os.O_WRONLY|os.O_TRUNC, 0600)
		if err != nil {
			return fmt.Errorf("could not reset oversized partial download: %w", err)
		}
		if err := partial.Close(); err != nil {
			return err
		}
		offset = 0
	}
	if offset == file.Size {
		if err := verifyDownloadedFile(partPath, file); err == nil {
			if err := replaceDownloadedFile(partPath, outputPath); err != nil {
				return fmt.Errorf("could not replace output file %q: %w", outputPath, err)
			}
			if err := os.Remove(statePath); err != nil && !os.IsNotExist(err) {
				return fmt.Errorf("download completed but resume state could not be removed: %w", err)
			}
			return nil
		}
		// The saved bytes are complete but failed verification, so restart from
		// byte zero instead of asking the server for an invalid empty range.
		offset = 0
	}

	openFlags := os.O_WRONLY
	if offset == 0 {
		openFlags |= os.O_TRUNC
	}
	partial, err := os.OpenFile(partPath, openFlags, 0600)
	if err != nil {
		return fmt.Errorf("could not open partial download: %w", err)
	}
	response, err := m.downloadBlobResponse(ctx, reqCtx, fileID, offset)
	if err != nil {
		_ = partial.Close()
		return err
	}
	copyErr := func() error {
		defer func() { _ = response.Body.Close() }()
		writeOffset, err := responseStartOffset(response, offset, file.Size)
		if err != nil {
			return err
		}
		if writeOffset == 0 {
			if err := partial.Truncate(0); err != nil {
				return err
			}
		}
		if _, err := partial.Seek(writeOffset, io.SeekStart); err != nil {
			return err
		}
		var writer io.Writer = partial
		remaining := file.Size - writeOffset
		if remaining > 0 {
			writer = NewProgressWriter(partial, remaining, "Downloading...", quiet)
		} else if response.ContentLength > 0 {
			writer = NewProgressWriter(partial, response.ContentLength, "Downloading...", quiet)
		}
		if _, err := io.Copy(writer, response.Body); err != nil {
			return err
		}
		return nil
	}()
	if syncErr := partial.Sync(); copyErr == nil && syncErr != nil {
		copyErr = syncErr
	}
	if closeErr := partial.Close(); copyErr == nil && closeErr != nil {
		copyErr = closeErr
	}
	if copyErr != nil {
		return resumableDownloadError(partPath, copyErr)
	}

	if err := verifyDownloadedFile(partPath, file); err != nil {
		if info, statErr := os.Stat(partPath); statErr == nil && info.Size() < file.Size {
			return resumableDownloadError(partPath, err)
		}
		_ = os.Remove(partPath)
		_ = os.Remove(statePath)
		return err
	}
	if err := replaceDownloadedFile(partPath, outputPath); err != nil {
		return fmt.Errorf("could not replace output file %q: %w", outputPath, err)
	}
	if err := os.Remove(statePath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("download completed but resume state could not be removed: %w", err)
	}
	return nil
}

func resumableDownloadError(partialPath string, err error) error {
	return utils.NewAppError(utils.NewCLIError(utils.ErrCodeNetworkError, fmt.Sprintf("Download is incomplete: %v", err)).
		WithRetryable(true).
		WithContext("partialPath", partialPath).
		Build())
}

func responseStartOffset(response *http.Response, requestedOffset, expectedSize int64) (int64, error) {
	switch response.StatusCode {
	case http.StatusOK:
		return 0, nil // The server ignored Range and sent the complete object.
	case http.StatusPartialContent:
		start, end, total, err := parseContentRange(response.Header.Get("Content-Range"))
		if err != nil {
			return 0, err
		}
		if end < start || (total >= 0 && end >= total) {
			return 0, fmt.Errorf("invalid Content-Range header %q", response.Header.Get("Content-Range"))
		}
		if start != requestedOffset {
			return 0, fmt.Errorf("server resumed at byte %d, expected byte %d", start, requestedOffset)
		}
		if expectedSize >= 0 && total >= 0 && total != expectedSize {
			return 0, fmt.Errorf("remote file size changed during download: got %d, expected %d", total, expectedSize)
		}
		return start, nil
	default:
		return 0, fmt.Errorf("unexpected download response status: %s", response.Status)
	}
}

func parseContentRange(value string) (start, end, total int64, err error) {
	if !strings.HasPrefix(value, "bytes ") {
		return 0, 0, 0, fmt.Errorf("invalid Content-Range header %q", value)
	}
	rangeAndTotal := strings.SplitN(strings.TrimPrefix(value, "bytes "), "/", 2)
	if len(rangeAndTotal) != 2 {
		return 0, 0, 0, fmt.Errorf("invalid Content-Range header %q", value)
	}
	byteRange := strings.SplitN(rangeAndTotal[0], "-", 2)
	if len(byteRange) != 2 {
		return 0, 0, 0, fmt.Errorf("invalid Content-Range header %q", value)
	}
	start, err = strconv.ParseInt(byteRange[0], 10, 64)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("invalid Content-Range header %q", value)
	}
	end, err = strconv.ParseInt(byteRange[1], 10, 64)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("invalid Content-Range header %q", value)
	}
	if rangeAndTotal[1] == "*" {
		return start, end, -1, nil
	}
	total, err = strconv.ParseInt(rangeAndTotal[1], 10, 64)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("invalid Content-Range header %q", value)
	}
	return start, end, total, nil
}

func verifyDownloadedFile(path string, file *types.DriveFile) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if info.Size() != file.Size {
		return fmt.Errorf("download size mismatch: got %d bytes, expected %d", info.Size(), file.Size)
	}
	if file.MD5Checksum == "" {
		return nil
	}
	content, err := os.Open(path)
	if err != nil {
		return err
	}
	h := md5.New()
	_, copyErr := io.Copy(h, content)
	closeErr := content.Close()
	if copyErr != nil {
		return copyErr
	}
	if closeErr != nil {
		return closeErr
	}
	if got := hex.EncodeToString(h.Sum(nil)); got != file.MD5Checksum {
		return fmt.Errorf("download checksum mismatch for %q", file.Name)
	}
	return nil
}

func readDownloadResumeState(path string) (downloadResumeState, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return downloadResumeState{}, err
	}
	var state downloadResumeState
	if err := json.Unmarshal(data, &state); err != nil {
		return downloadResumeState{}, err
	}
	return state, nil
}

func writeDownloadResumeState(path string, state downloadResumeState) error {
	data, err := json.Marshal(state)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".gdrv-resume-state-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	defer func() { _ = os.Remove(tmpPath) }()
	if err := tmp.Chmod(0600); err != nil {
		_ = tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpPath, path)
}

func replaceDownloadedFile(source, destination string) error {
	return os.Rename(source, destination)
}
