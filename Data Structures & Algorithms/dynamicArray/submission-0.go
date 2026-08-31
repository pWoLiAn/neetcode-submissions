type DynamicArray struct {
	array []int
}

func NewDynamicArray(capacity int) *DynamicArray {
	return &DynamicArray{array: make([]int,0,capacity)}
}

func (da *DynamicArray) Get(i int) int {
	return da.array[i]
}

func (da *DynamicArray) Set(i int, n int) {
	da.array[i]=n
}

func (da *DynamicArray) Pushback(n int) {
	da.array=append(da.array, n)
}

func (da *DynamicArray) Popback() int {
	last := da.array[len(da.array)-1]
	da.array=da.array[0:len(da.array)-1]
	return last
}

func (da *DynamicArray) resize() {
	c:=cap(da.array)
	n:=make([]int,0,2*c)
	_ = copy(n,da.array)
	da.array=n
}

func (da *DynamicArray) GetSize() int {
	return len(da.array)
}

func (da *DynamicArray) GetCapacity() int {
	return cap(da.array)
}
