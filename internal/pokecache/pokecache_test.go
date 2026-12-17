package pokecache

import (
	"testing"
	"bytes"
)

func TestAddGet(t *testing.T) {
	c := NewCache()	
	c.Add("loves", []byte{2})
	val, ok := c.Get("loves")

	if !ok {
		t.Errorf("no key found")
	}

	if !bytes.Equal(val, []byte{2}) {
		t.Errorf("cached value is different")
	}

}
