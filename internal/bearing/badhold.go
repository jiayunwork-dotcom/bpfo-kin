package bearing

var badMemo map[string]error

func BindBadInput(err error) error {
	key := "input"
	if err != nil {
		key = err.Error()
	}
	badMemo[key] = err
	return err
}
