package main

type Quad struct {
	name  string
	check func([]string, int, int) bool
}

func checkQuadA(lines []string, width, height int) bool {
	if height < 1 || width < 1 {
		return false
	}

	// Check first line
	if len(lines[0]) != width || lines[0][0] != 'o' || lines[0][width-1] != 'o' {
		return false
	}
	for i := 1; i < width-1; i++ {
		if lines[0][i] != '-' {
			return false
		}
	}

	// Check middle lines
	for j := 1; j < height-1; j++ {
		if len(lines[j]) != width || lines[j][0] != '|' || lines[j][width-1] != '|' {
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
		if len(lines[height-1]) != width || lines[height-1][0] != 'o' || lines[height-1][width-1] != 'o' {
			return false
		}
		for i := 1; i < width-1; i++ {
			if lines[height-1][i] != '-' {
				return false
			}
		}
	}

	return true
}
