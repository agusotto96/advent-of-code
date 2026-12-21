package exercises

import "strconv"

func parseInt64(line string) (int64, error) {
	return strconv.ParseInt(line, 10, 64)
}
