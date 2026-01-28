package heaps

type MinHeap struct {
	Data []int
}

func (m *MinHeap) ParentIndex(i int) int {

	return (i - 1) / 2

}

func (m *MinHeap) LeftIndex(i int) int {
	return (i * 2) + 1
}

func (m *MinHeap) RightIndex(i int) int {
	return (i * 2) + 2
}

func (m *MinHeap) Push(x int) {

	m.Data = append(m.Data, x)

	lastIndex := len(m.Data) - 1

	m.HeapifyUp(lastIndex)

}

func (m *MinHeap) HeapifyUp(index int) {

	for index > 0 && m.Data[m.ParentIndex(index)] > m.Data[index] {
		i := m.ParentIndex(index)
		m.Swap(i, index)
		index = i
	}

}

func (m *MinHeap) Swap(i, j int) {

	m.Data[i], m.Data[j] = m.Data[j], m.Data[i]

}

func (m *MinHeap) Pop() (int, bool) {
	if len(m.Data) == 0 {
		return 0, false
	}

	root := m.Data[0]

	lastIndex := len(m.Data) - 1

	m.Data[0] = m.Data[lastIndex]

	m.Data = m.Data[:lastIndex]

	m.HeapifyDown(0)

	return root, true
}

func (m *MinHeap) HeapifyDown(i int) {

	lastIndex := len(m.Data) - 1

	for m.LeftIndex(i) <= lastIndex {
		left := m.LeftIndex(i)
		right := m.RightIndex(i)
		smallest := left

		if right <= lastIndex && m.Data[right] < m.Data[left] {
			smallest = right

		}

		if m.Data[i] > m.Data[smallest] {
			m.Swap(i, smallest)
			i = smallest
		} else {
			break
		}
	}

}

func (m *MinHeap) ExtractMin() int {

	return m.Data[0]

}
