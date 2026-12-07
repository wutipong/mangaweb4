package server

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTotalPages(t *testing.T) {
	cases := []struct {
		count       int
		itemPerPage int32
		expected    int32
	}{
		{0, 10, 0},
		{0, 0, 0},
		{1, 10, 1},
		{10, 10, 1},
		{11, 10, 2},
		{20, 10, 2},
		{5, 2, 3},
		{5, 0, 1},
		{5, -1, 1},
	}

	for _, c := range cases {
		assert.Equal(t, c.expected, totalPages(c.count, c.itemPerPage), "count=%d itemPerPage=%d", c.count, c.itemPerPage)
	}
}
