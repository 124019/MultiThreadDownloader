// This method is made for some platform that don't support the folder download.
// Will develop in the future because it's not necessary for now.
package lib

import (
	"MultiThreadDownloader/downloader/lib/fetch_api"
)

func GetFolder(folderPath string, platform string) (fetch_api.File_FolderList, []error) {
    // TODO: Get the file and folder list from the specified folder path on the given platform
    return fetch_api.File_FolderList{}, nil
}

func GetCompleteFolder(folderPath string, platform string) ([]fetch_api.FileListItem, []error) {
    // TODO: Get the complete folder, including all files and files in the subfolders, from the specified folder path on the given platform
    return []fetch_api.FileListItem{}, nil
}