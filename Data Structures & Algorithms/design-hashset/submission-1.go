

// We define our Post Office with 1000 boxes
const numBuckets = 1000

type MyHashSet struct {
	// A slice of slices. 
    // The outer slice is the 1000 P.O. Boxes.
    // The inner slice is the stack of packages inside that specific box.
	buckets [][]int 
}

func Constructor() MyHashSet {
	return MyHashSet{
		buckets: make([][]int, numBuckets),
	}
}

// Our math trick to find the P.O. Box number
func (this *MyHashSet) hash(key int) int {
	return key % numBuckets
}

func (this *MyHashSet) Add(key int) {
	// If it's already in the set, do nothing!
	if this.Contains(key) {
		return
	}
	
	// Find the right P.O. Box
	boxNumber := this.hash(key)
	
	// Open the drawer and toss the new package onto the stack
	this.buckets[boxNumber] = append(this.buckets[boxNumber], key)
}

func (this *MyHashSet) Contains(key int) bool {
	boxNumber := this.hash(key)
	
	// Open the specific drawer and look through the stack
	for _, val := range this.buckets[boxNumber] {
		if val == key {
			return true // Found it!
		}
	}
	return false // Looked through the whole drawer, wasn't there.
}

func (this *MyHashSet) Remove(key int) {
	boxNumber := this.hash(key)
	drawer := this.buckets[boxNumber]

	// Look through the stack in the drawer
	for i, val := range drawer {
		if val == key {
			// FAANG Trick: Swap and Pop
			lastIndex := len(drawer) - 1
			drawer[i] = drawer[lastIndex]        // 1. Move the last item to overwrite the target
			this.buckets[boxNumber] = drawer[:lastIndex] // 2. Chop off the last item
			return
		}
	}
}