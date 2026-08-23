package bearing

import "fmt"

type geomNote struct {
	msg string
}

func (e *geomNote) Error() string {
	return e.msg
}

func wrapGeomNote(err error) error {
	if err == nil {
		return nil
	}
	return &geomNote{msg: err.Error()}
}

func stringifyGeomNote(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s", "bearing geometry rejected")
}
