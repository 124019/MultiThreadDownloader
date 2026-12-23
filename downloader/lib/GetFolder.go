// This method is made for some platform that don't support the folder download.
// Will develop in the future because it's not necessary for now.
package lib

import (
	"MultiThreadDownloader/downloader/lib/fetchApi"
)

func GetFolder(folderPath string, platform string) (fetchApi.File_FolderList, []error) {
    // TODO: Get the file and folder list from the specified folder path on the given platform
    return fetchApi.File_FolderList{}, nil
}

func GetCompleteFolder(folderPath string, platform string) ([]fetchApi.FileListItem, []error) {
    // TODO: Get the complete folder, including all files and files in the subfolders, from the specified folder path on the given platform
    return []fetchApi.FileListItem{}, nil
}