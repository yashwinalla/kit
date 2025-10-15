package cache

// MockList for mocking cache List
type MockList struct {
	Key string
	Arr interface{}
}

var _ List = (*MockList)(nil)

func (m *MockList) LPush(key string, arr interface{}) (bool, error) {
	m.Key = key
	m.Arr = arr
	return true, nil
}

func (m *MockList) RPush(key string, arr interface{}) (bool, error) {
	m.Key = key
	m.Arr = arr
	return true, nil
}

func (m *MockList) LRange(key string, startIndex int, endIndex int) ([]string, error) {
	return nil, nil
}

func (m *MockList) LRem(key string, index int, value interface{}) (bool, error) {
	return true, nil
}
