const numBuckets = 1000

// 1. We create our "Folder" blueprint
type KV struct {
	key   int
	value int
}


type MyHashMap struct {
    buckets [][]KV
}

func Constructor() MyHashMap {
	return MyHashMap{
		buckets: make([][]KV, numBuckets),
	}
}

// 3. The Math Trick to find the Drawer
func (this *MyHashMap) hash(key int) int {
	return key % numBuckets
}

// 4. PUT: Insert a new folder, OR update an existing one!
func (this *MyHashMap) Put(key int, value int) {
	boxNum := this.hash(key)
	drawer := this.buckets[boxNum]

	// Look through the folders in this drawer...
	for i, folder := range drawer {
		// TRAP AVOIDED: If the folder already exists, just update the paper inside!
		if folder.key == key {
			this.buckets[boxNum][i].value = value
			return
		}
	}

	// If we looked through the whole drawer and didn't find the folder, create a new one!
	newFolder := KV{key: key, value: value}
	this.buckets[boxNum] = append(this.buckets[boxNum], newFolder)
}

// 5. GET: Look for the folder and read the paper inside
func (this *MyHashMap) Get(key int) int {
	boxNum := this.hash(key)
	drawer := this.buckets[boxNum]

	// Look through the folders...
	for _, folder := range drawer {
		if folder.key == key {
			return folder.value // Found it! Read the salary.
		}
	}
	
	return -1 // Folder doesn't exist.
}

// 6. REMOVE: Throw the folder in the trash using our Swap and Pop trick!
func (this *MyHashMap) Remove(key int) {
	boxNum := this.hash(key)
	drawer := this.buckets[boxNum]

	for i, folder := range drawer {
		if folder.key == key {
			// SWAP AND POP (O(1) Deletion!)
			lastIndex := len(drawer) - 1
			drawer[i] = drawer[lastIndex]               // Overwrite with the last folder
			this.buckets[boxNum] = drawer[:lastIndex]   // Chop off the last folder
			return
		}
	}
}
