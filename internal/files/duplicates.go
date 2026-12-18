package files

import (
	"context"
	"sort"

	"github.com/dl-alexandre/gdrv/internal/types"
)

const DefaultDuplicateScanLimit = 10000

type DuplicateOptions struct {
	ParentID string
	PageSize int
	MaxFiles int
}

type DuplicateGroup struct {
	MD5Checksum string             `json:"md5Checksum"`
	Size        int64              `json:"size"`
	Files       []*types.DriveFile `json:"files"`
}

type DuplicateResult struct {
	Groups           []DuplicateGroup `json:"groups"`
	ScannedFiles     int              `json:"scannedFiles"`
	MaxFiles         int              `json:"maxFiles"`
	Truncated        bool             `json:"truncated"`
	IncompleteSearch bool             `json:"incompleteSearch"`
}

// FindDuplicates groups regular Drive files that have the same non-empty MD5
// checksum and size. It only lists metadata and never changes Drive contents.
func (m *Manager) FindDuplicates(ctx context.Context, reqCtx *types.RequestContext, opts DuplicateOptions) (*DuplicateResult, error) {
	maxFiles := opts.MaxFiles
	if maxFiles <= 0 {
		maxFiles = DefaultDuplicateScanLimit
	}
	pageSize := opts.PageSize
	if pageSize <= 0 || pageSize > 1000 {
		pageSize = 1000
	}

	result := &DuplicateResult{Groups: []DuplicateGroup{}, MaxFiles: maxFiles}
	allFiles := make([]*types.DriveFile, 0, min(maxFiles, pageSize))
	pageToken := ""
	for {
		remaining := maxFiles - len(allFiles)
		if remaining <= 0 {
			result.Truncated = pageToken != ""
			break
		}
		currentPageSize := min(pageSize, remaining)
		page, err := m.List(ctx, reqCtx, ListOptions{
			ParentID:  opts.ParentID,
			PageSize:  currentPageSize,
			PageToken: pageToken,
			Fields:    "id,name,mimeType,size,md5Checksum,modifiedTime,parents,webViewLink",
		})
		if err != nil {
			return nil, err
		}
		allFiles = append(allFiles, page.Files...)
		result.IncompleteSearch = result.IncompleteSearch || page.IncompleteSearch
		pageToken = page.NextPageToken
		if pageToken == "" {
			break
		}
	}

	result.ScannedFiles = len(allFiles)
	result.Groups = GroupDuplicateFiles(allFiles)
	return result, nil
}

// GroupDuplicateFiles is pure so duplicate grouping can be verified with local
// fixtures without a Drive connection.
func GroupDuplicateFiles(files []*types.DriveFile) []DuplicateGroup {
	type key struct {
		checksum string
		size     int64
	}
	groups := make(map[key][]*types.DriveFile)
	for _, file := range files {
		if file == nil || file.MD5Checksum == "" || file.MimeType == "application/vnd.google-apps.folder" {
			continue
		}
		groupKey := key{checksum: file.MD5Checksum, size: file.Size}
		groups[groupKey] = append(groups[groupKey], file)
	}

	duplicates := make([]DuplicateGroup, 0)
	for groupKey, groupFiles := range groups {
		if len(groupFiles) < 2 {
			continue
		}
		sort.Slice(groupFiles, func(i, j int) bool {
			if groupFiles[i].Name == groupFiles[j].Name {
				return groupFiles[i].ID < groupFiles[j].ID
			}
			return groupFiles[i].Name < groupFiles[j].Name
		})
		duplicates = append(duplicates, DuplicateGroup{
			MD5Checksum: groupKey.checksum,
			Size:        groupKey.size,
			Files:       groupFiles,
		})
	}
	sort.Slice(duplicates, func(i, j int) bool {
		if duplicates[i].MD5Checksum == duplicates[j].MD5Checksum {
			return duplicates[i].Size < duplicates[j].Size
		}
		return duplicates[i].MD5Checksum < duplicates[j].MD5Checksum
	})
	return duplicates
}
