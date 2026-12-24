package core
import (
	"fmt"
)
func ChunkRangeInit(intervals []CHUNK_Range) []CHUNK_Range { // BaiduNetdisk is supported
	var result []CHUNK_Range
	for i := range intervals {
		Range := fmt.Sprintf("bytes=%d-%d", intervals[i].St, intervals[i].Ed)
		result = append(result, CHUNK_Range{
			St: intervals[i].St,
			Ed: intervals[i].Ed,
			No: intervals[i].No,
			Header: Range,
		})
	}
	// fmt.Println(result)
	return result
}