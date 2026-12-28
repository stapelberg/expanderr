package ifinit

func remove() error { return nil }

func cleanup() error {
	if err := remove(); err != nil {
		return err
	}
	return nil
}
