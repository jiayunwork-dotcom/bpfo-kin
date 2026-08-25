package kinematics

var nanMemo map[string]error

func bindNaNFreq(err error) error {
	key := "freq"
	if err != nil {
		key = err.Error()
	}
	nanMemo[key] = err
	return err
}
