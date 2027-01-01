package core

func GetMapAllStringValues(m map[int64]string) []string {
	res := make([]string, 0)

	for _, v := range m {
		res = append(res, v)
	}

	return res
}
