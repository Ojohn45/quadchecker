package main

func checkQuadC(lines []string, width, height int) bool {
	if height < 1 || width < 1 {
		return false
	}

	// Check first line
	if len(lines[0]) != width || lines[0][0] != 'A' || lines[0][width-1] != 'A' {
		return false
	}
	for i := 1; i < width-1; i++ {
		if lines[0][i] != 'B' {
			return false
		}
	}

	// Check middle lines
	for j := 1; j < height-1; j++ {
		if len(lines[j]) != width || lines[j][0] != 'B' || lines[j][width-1] != 'B' {
			return false
		}
		for i := 1; i < width-1; i++ {
			if lines[j][i] != ' ' {
				return false
			}
		}
	}

	// Check last line (if height > 1)
	if height > 1 {
		if len(lines[height-1]) != width || lines[height-1][0] != 'C' || lines[height-1][width-1] != 'C' {
			return false
		}
		for i := 1; i < width-1; i++ {
			if lines[height-1][i] != 'B' {
				return false
			}
		}
	}

	return true
}
