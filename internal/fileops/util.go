package fileops

import "regexp"

func compilePattern(pattern string) (*regexp.Regexp, error) {
	return regexp.Compile(pattern)
}
