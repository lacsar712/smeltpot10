package melt

import "fmt"

func FanoutMark(targets []string, fn func(string) error) (done bool, err error) {
	if len(targets) == 0 {
		return true, nil
	}
	var first error
	for _, t := range targets {
		if e := fn(t); e != nil && first == nil {
			first = e
		}
	}
	if first != nil {
		// 整批 Done 必须与支路结果对齐：只要有一座铁口报错，
		// 该批就未全线出铁完成，Done 不能置真，否则值班会误判全线完成。
		return false, fmt.Errorf("%s fanout incomplete: %w", "smeltpot", first)
	}
	return true, nil
}
