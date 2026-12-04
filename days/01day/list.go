package main

type OrderedList struct {
	values []*Point
}

func NewOrderedList() *OrderedList {
	return &OrderedList{
		values: []*Point{},
	}
}

func (ol *OrderedList) add(value int) {
	index := -1

	for i := 0; i < len(ol.values); i++ {
		p := ol.values[i]
		if p.getValue() == value {
			p.increment()
			index = i
			break
		}
	}

	if index < 0 { //means not found on list. create a new entry
		p := newPoint(value)
		ol.values = append(ol.values, p)
		index = len(ol.values) - 1
	}

	ol.reordered(index)
}

func (ol *OrderedList) reordered(index int) {
	for i := index; i > 0; i-- {
		if ol.values[i].count > ol.values[i-1].count {
			temp := ol.values[i]
			ol.values[i] = ol.values[i-1]
			ol.values[i-1] = temp
		} else {
			break
		}
	}
}

type Point struct {
	value int
	count int
}

func newPoint(value int) *Point {
	return &Point{
		value: value,
		count: 1,
	}
}

func (p *Point) increment() {
	p.count += 1
}

func (p *Point) getValue() int {
	return p.value
}
