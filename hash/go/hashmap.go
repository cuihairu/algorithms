// Package hash provides hash table data structures.
//
// Not thread-safe: HashMap has no synchronization; concurrent use requires the caller to add its own locking.
package hash

// HashMap is a string-keyed hash table using separate chaining, doubling the bucket count (double-and-grow) once the load factor exceeds 1.
type HashMap struct {
	buckets [][]entry
	size    int
}

type entry struct {
	key   string
	value any
}

const (
	initialBuckets = 16
	maxLoadFactor  = 1.0
)

func NewHashMap() *HashMap {
	return &HashMap{
		buckets: make([][]entry, initialBuckets),
	}
}

func (this *HashMap) Size() int {
	return this.size
}

func (this *HashMap) IsEmpty() bool {
	return this.size == 0
}

// Put writes a key/value pair; an existing key is overwritten and its old value returned.
func (this *HashMap) Put(key string, value any) (old any, existed bool) {
	if float64(this.size+1)/float64(len(this.buckets)) > maxLoadFactor {
		this.resize()
	}
	idx := this.indexOf(key)
	for i := range this.buckets[idx] {
		if this.buckets[idx][i].key == key {
			old = this.buckets[idx][i].value
			this.buckets[idx][i].value = value
			return old, true
		}
	}
	this.buckets[idx] = append(this.buckets[idx], entry{key: key, value: value})
	this.size++
	return nil, false
}

// Get reads a key's value; it returns false when the key is absent.
func (this *HashMap) Get(key string) (any, bool) {
	idx := this.indexOf(key)
	for i := range this.buckets[idx] {
		if this.buckets[idx][i].key == key {
			return this.buckets[idx][i].value, true
		}
	}
	return nil, false
}

// Contains reports whether a key exists.
func (this *HashMap) Contains(key string) bool {
	_, ok := this.Get(key)
	return ok
}

// Delete removes a key, returning its old value when present.
func (this *HashMap) Delete(key string) (old any, existed bool) {
	idx := this.indexOf(key)
	for i := range this.buckets[idx] {
		if this.buckets[idx][i].key == key {
			old = this.buckets[idx][i].value
			this.buckets[idx] = append(this.buckets[idx][:i], this.buckets[idx][i+1:]...)
			this.size--
			return old, true
		}
	}
	return nil, false
}

// Keys returns all keys in unspecified order.
func (this *HashMap) Keys() []string {
	keys := make([]string, 0, this.size)
	for _, bucket := range this.buckets {
		for _, e := range bucket {
			keys = append(keys, e.key)
		}
	}
	return keys
}

// fnv1a is the 32-bit FNV-1a hash.
func fnv1a(key string) uint32 {
	var h uint32 = 2166136261
	for i := 0; i < len(key); i++ {
		h ^= uint32(key[i])
		h *= 16777619
	}
	return h
}

func (this *HashMap) indexOf(key string) int {
	// The bucket count is always a power of two and far below the uint32 maximum, so the mask conversion cannot actually overflow; gosec G115 is a false positive.
	return int(fnv1a(key) & uint32(len(this.buckets)-1)) // #nosec G115
}

func (this *HashMap) resize() {
	old := this.buckets
	this.buckets = make([][]entry, len(old)*2)
	this.size = 0
	for _, bucket := range old {
		for _, e := range bucket {
			idx := this.indexOf(e.key)
			this.buckets[idx] = append(this.buckets[idx], e)
			this.size++
		}
	}
}
