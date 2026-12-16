// Copyright (c) 2024 Erik Kassubek
//
// File: resources.go
// Brief: Resources
//
// Author: Erik Kassubek
//
// License: BSD-3-Clause

package trace

// ========================================================
// MARK: Resource
// ========================================================

var shortIDs = make(map[int]int) // long ID -> short ID
var minShortID int = 1

var elementWihoutResource = make(map[int][]Element)

type Resource struct {
	id      int
	shortID int
	alloc   *ElementAlloc
	info    int
}

func NewResource(id int, alloc *ElementAlloc, info int) *Resource {
	if short, ok := shortIDs[id]; ok {
		return &Resource{id: id, shortID: short, alloc: alloc, info: info}
	}

	shortIDs[id] = minShortID
	minShortID++

	return &Resource{id: id, shortID: shortIDs[id], alloc: alloc, info: info}
}

func (this *Resource) Id() int {
	return this.id
}

func (this *Resource) Alloc() *ElementAlloc {
	if this == nil {
		return nil
	}
	return this.alloc
}

func (this *Resource) Info() int {
	return this.info
}

// AddElement adds a resouce if elem has a resource and if it is not created yet
func (this *Trace) AddResource(alloc *ElementAlloc, info int) *Resource {
	id := alloc.ResourceID()

	res := NewResource(id, alloc, info)
	this.resources[id] = res

	for _, c := range elementWihoutResource[id] {
		c.setResource(res)
	}

	return res
}

func (this *Trace) FindResource(id int) *Resource {
	return this.resources[id]
}

func (this *Trace) setResource(e Element) {
	id := e.ResourceID()
	r := this.FindResource(id)

	if r == nil {
		if _, ok := elementWihoutResource[id]; !ok {
			elementWihoutResource[id] = make([]Element, 0)
		}
		elementWihoutResource[id] = append(elementWihoutResource[id], e)
		return
	}

	e.setResource(r)
}
