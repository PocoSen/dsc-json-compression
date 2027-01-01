package dictionary

import (
	"DSC_Middleware_Core/dsc/framework/instance/cbor_fastlz_dsc"
	"fmt"
	"testing"
)

func TestCountKeyFrequent(t *testing.T) {
	// 创建一个复杂JSON
	jsonObj := map[string]interface{}{
		"a": 1,
		"b": []interface{}{
			1,
			map[string]interface{}{
				"a": 1,
				"b": 2,
				"c": 3},
			"3",
			[]interface{}{
				1,
				map[string]interface{}{"a": 1, "b": 2, "c": 3}},
		},
		"c": map[string]interface{}{
			"a": 1,
			"b": 2,
			"c": map[string]interface{}{
				"a": 1,
				"b": 2,
			},
		},
	}
	t.Log(CountKeyFrequent(append([]map[string]interface{}{}, jsonObj)))
	t.Log(CountKeyFrequent(append([]map[string]interface{}{}, jsonObj, jsonObj)))
}

func TestA(t *testing.T) {
	jsonStr := `{"iccid":"000000000000000000000","sensors":{"voltage":220.5,"current":15.3,"temperature":26.7,"light_intensity":350},"status":"ALL_SYSTEMS_OK","network_signal_strength":75}`
	dict := map[string]int{
		"sensors":                 3,
		"iccid":                   7,
		"voltage":                 4,
		"current":                 5,
		"temperature":             2,
		"light_intensity":         1,
		"status":                  6,
		"network_signal_strength": 0,
	}
	fmt.Println(len([]byte(jsonStr)))

	compress, err := cbor_fastlz_dsc.Compress(jsonStr, dict)
	if err != nil {
		return
	}
	fmt.Println(len(compress))

	fmt.Println((float64(len(compress)) / float64(len([]byte(jsonStr))-len(compress))) * 100.0)
}
