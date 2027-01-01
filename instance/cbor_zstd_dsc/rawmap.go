package cbor_zstd_dsc

// RawMap converts a JSON object to a CBOR-encodable map without DSC key substitution.
// Used for training a Zstd dictionary in the plain-CBOR input domain.
func RawMap(data map[string]interface{}) map[interface{}]interface{} {
	return rawMap(data)
}

func rawMap(data map[string]interface{}) map[interface{}]interface{} {
	res := make(map[interface{}]interface{}, len(data))
	for k, v := range data {
		switch t := v.(type) {
		case map[string]interface{}:
			res[k] = rawMap(t)
		case []interface{}:
			res[k] = rawArr(t)
		default:
			res[k] = v
		}
	}
	return res
}

func rawArr(a []interface{}) []interface{} {
	res := make([]interface{}, len(a))
	for i, v := range a {
		switch t := v.(type) {
		case map[string]interface{}:
			res[i] = rawMap(t)
		case []interface{}:
			res[i] = rawArr(t)
		default:
			res[i] = v
		}
	}
	return res
}
