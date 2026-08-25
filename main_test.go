package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerateRandomElements(t *testing.T) {
	dataList := []int{10000, 0, -1, 1}

	lenList := []int{10000, 0, 0, 1}

	for i, num := range dataList {
		sl := generateRandomElements(num)
		assert.Len(t, sl, lenList[i])
	}
}

func TestMaximum(t *testing.T) {
	dataList := [][]int{
		{334, 1, 0, 111, 223, 777, 151, 133},
		{17, 1, 0, 31, 28, 111, 23910, 3232, 8249},
		{0},
		{},
	}

	results := []int{
		777,
		23910,
		0,
		0,
	}

	for i, data := range dataList {
		maxNum := maximum(data)
		assert.Equal(t, results[i], maxNum)
	}
}

func TestMaxChunks(t *testing.T) {
	dataList := [][]int{
		{234234, 5443, 1, 0, 13234, 1333, 9235},
		{7543, 4928, 281, 93234, 1, 0, 1345},
		{0},
		{},
	}

	results := []int{
		234234,
		93234,
		0,
		0,
	}

	for i, data := range dataList {
		max := maxChunks(data)
		require.Equal(t, results[i], max)

		maxNum := maximum(data)
		assert.Equal(t, max, maxNum)
	}
}
