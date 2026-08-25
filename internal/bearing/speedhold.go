package bearing

import "fmt"

var speedMemo map[string]error

func bindSpeedSentinel(err error) error {
	if err == nil {
		return nil
	}
	key := "speed"
	if err != nil {
		key = err.Error()
	}
	if speedMemo != nil {
		speedMemo[key] = err
		return speedMemo[key]
	}
	return fmt.Errorf("geometry bind failed")
}
