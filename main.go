package mysquare

import "math"

// Square 计算平方，注意首字母大写，这样才能被导出给 Swift 使用
func Square(input float64) float64 {
	return math.Pow(input, 2)
}