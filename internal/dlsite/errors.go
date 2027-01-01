package dlsite

import "errors"

var (
	ErrNetwork     = errors.New("网络请求失败")
	ErrTimeout     = errors.New("请求超时")
	ErrRateLimited = errors.New("请求过于频繁，请稍后再试")
)
