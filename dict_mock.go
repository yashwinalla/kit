package cache

// MockDict for mocking cache List
type MockDict struct {
	Key   string
	Value string
}

var _ Dict = (*MockDict)(nil)

func (m *MockDict) Get(key string) (string, error) {
	return m.Value, nil
}

func (m *MockDict) Set(key string, value string, ttl int) error {
	m.Key = key
	m.Value = value
	return nil
}

func (m *MockDict) Delete(key string) error {
	m.Key = ""
	m.Value = ""
	return nil
}

func (m *MockDict) Exists(key string) (bool, error) {
	if key != "" {
		return true, nil
	}
	return false, nil
}
