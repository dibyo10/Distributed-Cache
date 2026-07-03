package lru

import "testing"

func TestGetMiss(t *testing.T){
	c := NewCache[string](2)
    _, ok := c.Get("nope")
    if ok {
        t.Errorf("expected miss, got hit")
    }
}

func TestPutThenGet(t *testing.T){
	c:= NewCache[string](2)

	c.Put("a", "apple")

	result, ok := c.Get("a")

	if !ok{
		t.Errorf("expected to find key 'a' but got a miss")
	}
	if result!="apple"{
		t.Errorf("expected to get 'apple' for key 'a' but got - %v",result)
	}
}

func TestUpdateOverwrites(t *testing.T){

	c:=NewCache[string](2)

	c.Put("a" , "apple")
	c.Put("b" , "banana")

	c.Put("a" , "cat")

	n,ok:= c.Get("a")

	if !ok{
		t.Errorf("no key 'a' found!")
	}
	if n!="cat"{
		t.Errorf("the value didnt update")
	}
}

func TestEviction(t *testing.T){
	c:= NewCache[string](2)

	c.Put("a", "apple")
	c.Put("b", "banana")
	c.Put("c","cat")

	_,ok:=c.Get("a")

	if ok{
		t.Errorf("key 'a' wasnt supposed to be found")
	}
}

func TestRecency(t *testing.T){

	c:=NewCache[string](2)

	c.Put("a", "apple")
	c.Put("b", "banana")
	c.Get("a")
	c.Put("c","cat")

	_,ok:=c.Get("b")

	if ok{
		t.Errorf("key 'b' wasnt supposed to be found")
	}

}