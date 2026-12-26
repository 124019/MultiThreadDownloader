package main

// TODO: Finish the download pool (0.5.0)
// TODO: Add a setting file to the downloader (0.6.0)
// TODO: Get full folder (Future...)
// TODO: Add a Quark Downloader (Future...)
// TODO: Add a GUI (1.0.0)

import (
	"MultiThreadDownloader/downloader/core"
	"MultiThreadDownloader/downloader/lib"
	"encoding/json"
	"os"
	"MultiThreadDownloader/downloader/lib/fetch_api"
	"fmt"
	"time"
)

var maxDownloadThread = 2 // DO NOT MAKE IT TOO BIG, OR YOUR ACCOUNT MAY BE BANNED.
var chunkSize = 256 * 1024
var ND_Path = "/我的资源/爱言叶5动态素材包" // root path : "/" 
var platform = "BaiduNetdisk"
var RetryTimeInterval = 3 * time.Second
var maxWritingThread = 15
// For TEST, it will be post by frontend, but now we just hardcode it here.

var downloadPath = "./download" // Will allow users to choose the download path
var downloadingTaskExtension = ".dlt"


func main() {
	// TODO: Load the download pool

	// Get File/Folder List
	File_FolderList, err := fetch_api.GetFileList(ND_Path, platform)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return 
	}
	fmt.Println(File_FolderList) // For TEST

	// Post File_FOlderList to frontend
	// TODO: If FolderList

	// If FileList:

	fileList := File_FolderList.FileList // Get all infomation in the list

	var select_file_list []fetch_api.FileListItem
	select_file_list = append(select_file_list, fileList[0]) // Responsed from frontend

	fmt.Printf("select_file_list: %v", select_file_list)

	file_info_with_url, err := fetch_api.GetFileInfo(select_file_list, platform)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Printf("File Info: %v\n", file_info_with_url)
	info0 := file_info_with_url[0] // TODO: Get all info
	url := info0.Dlink
	totalSize := info0.Size
	filename := info0.Filename
	
	fmt.Printf("total size: %d bytes\n", totalSize)
	fmt.Printf("filename: %s\n", filename)

	baidu_header_data, err := os.ReadFile("./netdisk/static/headers/Baidu_fetchURL_header.json")
	if err != nil {
		fmt.Printf("read file error: %v\n", err)
	}
	headers := map[string]string{}
	err = json.Unmarshal(baidu_header_data, &headers)
	if err != nil {
		fmt.Printf("unmarshal json data failed:while reading headers, %v\n", err)
		return
	}

	response, err := core.NetRequest("https://d.pcs.baidu.com/", "GET", headers, nil, 30) // Get Latency
	if err != nil {
		fmt.Printf("Get Latency error, try to check your internet: %v\n", err)
		return
	}
	fmt.Printf("Latency: %d ms\n", response.ReqElapsed / 1000000)

	chunk_range := core.ChunkRangeInit(core.InitChunksIndex(totalSize, chunkSize))
	// fmt.Println(chunk)
	chunk_range_len := len(chunk_range)
	fmt.Printf("total chunk number: %d\n", chunk_range_len)

	f, err := lib.CreatePlaceholderFile(downloadPath, totalSize, filename, downloadingTaskExtension)
	if err != nil {
		fmt.Printf("create placeholder file error: %v\n", err)
		return
	}
	fmt.Printf("placeholder file created successfully: %s\n", f.F.Name())

	ok, incompleteTask, err := lib.MultiTGet(lib.Task{URL: url, Headers: headers, Chunks: chunk_range, WriteTo: *f}, lib.MultiTGetConfig{RetryTimeInterval: RetryTimeInterval, MaxRetryTimes: 2, MaxDownloadThread: maxDownloadThread, MaxWritingThread: maxWritingThread, SingleChunkTimeout: 5, MaxConcurrent: 4})
	if err != nil || ok != true {
		fmt.Printf("ERRORS\n=====\n%v\nINCOMPLETE TASK\n=====\n%v\n", err, incompleteTask)
		return
	}
	core.RenameFile(f.F.Name(), filename)
}