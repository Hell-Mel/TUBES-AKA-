package main

// ============================================================================
// 1. BINARY SEARCH ITERATIF — Kompleksitas Waktu: O(log n), Ruang: O(1)
// ============================================================================
func binarySearchIteratif(arr []ChargingSession, target float64, attr int) (int, int) {
	low, high, steps := 0, len(arr)-1, 0
	for low <= high {
		steps++
		mid := low + (high-low)/2
		val := getAttr(arr[mid], attr)
		if val == target {
			return mid, steps
		} else if val < target {
			low = mid + 1
		} else {
			high = mid - 1
		}
	}
	return -1, steps
}

// Pencarian rentang [minVal, maxVal] secara iteratif (Lower Bound + Upper Bound)
func rangeSearchIteratif(arr []ChargingSession, minVal, maxVal float64, attr int) (int, int, int) {
	steps := 0

	// Lower Bound: indeks pertama dengan nilai >= minVal
	low, high := 0, len(arr)
	for low < high {
		steps++
		mid := low + (high-low)/2
		if getAttr(arr[mid], attr) < minVal {
			low = mid + 1
		} else {
			high = mid
		}
	}
	startIdx := low

	// Upper Bound: indeks pertama dengan nilai > maxVal
	low, high = 0, len(arr)
	for low < high {
		steps++
		mid := low + (high-low)/2
		if getAttr(arr[mid], attr) <= maxVal {
			low = mid + 1
		} else {
			high = mid
		}
	}
	return startIdx, low - 1, steps
}

// ============================================================================
// 2. BINARY SEARCH REKURSIF — Kompleksitas Waktu: O(log n), Ruang: O(log n)
// ============================================================================
func binarySearchRekursif(arr []ChargingSession, target float64, low, high, attr, steps int) (int, int) {
	if low > high {
		return -1, steps
	}
	steps++
	mid := low + (high-low)/2
	val := getAttr(arr[mid], attr)
	if val == target {
		return mid, steps
	} else if val < target {
		return binarySearchRekursif(arr, target, mid+1, high, attr, steps)
	}
	return binarySearchRekursif(arr, target, low, mid-1, attr, steps)
}

func boundRekursif(arr []ChargingSession, key float64, low, high, attr, steps int, upper bool) (int, int) {
	if low >= high {
		return low, steps
	}
	steps++
	mid := low + (high-low)/2
	val := getAttr(arr[mid], attr)
	if (!upper && val < key) || (upper && val <= key) {
		return boundRekursif(arr, key, mid+1, high, attr, steps, upper)
	}
	return boundRekursif(arr, key, low, mid, attr, steps, upper)
}

// Pencarian rentang [minVal, maxVal] secara rekursif
func rangeSearchRekursif(arr []ChargingSession, minVal, maxVal float64, attr int) (int, int, int) {
	sIdx, s1 := boundRekursif(arr, minVal, 0, len(arr), attr, 0, false)
	eIdx, s2 := boundRekursif(arr, maxVal, 0, len(arr), attr, 0, true)
	return sIdx, eIdx - 1, s1 + s2
}
