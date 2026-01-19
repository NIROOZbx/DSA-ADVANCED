package hashing

import "fmt"

type Entry struct {
	Key   string
	Value interface{}
	Next  *Entry
}

type Hashtable struct {
	Buckets []*Entry
	Size    int
}

func (ht *Hashtable) NewHashTable(size int) *Hashtable {

	if size < 1 {
		size = 1
	}

	return &Hashtable{Buckets: make([]*Entry, size)}

}

func (ht *Hashtable) Index(key string) uint64 {

	fmt.Println(len(ht.Buckets))

	return Hashing(key) % uint64(len(ht.Buckets))

}

// func ProcessValue(value interface{}){
// 	switch v:=value.(type){
// 	case string:
// 		value.(string)
// 	}
// }

func (ht *Hashtable) Resize(newSize int) {

	old := ht.Buckets

	ht.Buckets = make([]*Entry, newSize)
	ht.Size = 0

	for _, head := range old {
		for e := head; e != nil; e = e.Next {
			i := ht.Index(e.Key)
			ht.Buckets[i] = &Entry{Value: e.Value, Key: e.Key, Next: ht.Buckets[i]}
			ht.Size++
		}
	}

}

func (ht *Hashtable) Insert(key string, value interface{}) {

	loadFactor := float64(ht.Size) / float64(len(ht.Buckets))
	if loadFactor > 0.75 {
		ht.Resize(len(ht.Buckets) * 2) 
	}

	index := ht.Index(key)
	head := ht.Buckets[index]

	for e := head; e != nil; e = e.Next {
		if e.Key == key {
			e.Value = value
			return
		}
	}

	ht.Buckets[index] = &Entry{Key: key, Value: value, Next: head}
	ht.Size++

}

func (ht *Hashtable) Get(key string) (interface{}, bool) {
	index := ht.Index(key)
	head := ht.Buckets[index]

	for e := head; e != nil; e = e.Next {
		if e.Key == key {
			return e.Value, true
		}
	}
	return nil, false
}

func (ht *Hashtable) Delete(key string) {
	index := ht.Index(key)

	if ht.Buckets[index] == nil {
		return
	}
	if ht.Buckets[index].Key == key {
		ht.Buckets[index] = ht.Buckets[index].Next
		ht.Size--
		return
	}

	for e := ht.Buckets[index]; e != nil; e = e.Next {
		if e.Next.Key == key {
			e.Next = e.Next.Next
			ht.Size--
			return

		}
	}

}

func (ht *Hashtable)Print(key string){
index:=ht.Index(key)

head:=ht.Buckets[index]

for e:=head;e!=nil;e=e.Next{
	if e.Key==key{
		fmt.Println("The key is",e.Key,"The value is",e.Value)
	}
}
}