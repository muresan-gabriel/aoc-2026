package utils

func Check(e error) {
	if e != nil {
		panic(e)
	}
}

func GetMapKey(mapToGetKeyFrom map[string]int, valueToGetKeyFor int) (keyToReturn string) {
	for key, value := range mapToGetKeyFrom {
		if value == valueToGetKeyFor {
			keyToReturn = key
			return
		}
	}
	return
}
