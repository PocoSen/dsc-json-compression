package core

import "DSC_Middleware_Core/dsc/framework/dictionary/flws"

func ExportNewDictionary(ct map[string]int64, w float64) (map[string]int, error) {
	return flws.ExportDict(ct, w)
}
