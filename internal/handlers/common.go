package handlers

import "strings"

// 错误检查辅助函数
func isDuplicateKeyError(err error) bool {
	// 检查MySQL重复键错误或类似的数据库约束违规
	errStr := err.Error()
	return contains(errStr, "duplicate", "unique", "constraint", "already exists")
}

func isNotFoundError(err error) bool {
	// 检查记录未找到错误
	errStr := err.Error()
	return contains(errStr, "not found", "no rows", "record not found")
}

func contains(str string, substrings ...string) bool {
	str = strings.ToLower(str)
	for _, substring := range substrings {
		if strings.Contains(str, strings.ToLower(substring)) {
			return true
		}
	}
	return false
}