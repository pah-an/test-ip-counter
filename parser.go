package main

// ParseIPv4 converts an IPv4 address string to uint32.
// Returns the IP as uint32 and a boolean indicating if parsing was successful.
func ParseIPv4(b []byte) (uint32, bool) {
	var parts [4]uint32
	idx := 0
	cur := uint32(0)

	for _, c := range b {
		if c >= '0' && c <= '9' {
			cur = cur*10 + uint32(c-'0')
			if cur > 255 {
				return 0, false
			}
		} else if c == '.' {
			if idx >= 4 {
				return 0, false
			}
			parts[idx] = cur
			idx++
			cur = 0
		} else {
			return 0, false
		}
	}

	if idx != 3 {
		return 0, false
	}
	parts[3] = cur

	if parts[3] > 255 {
		return 0, false
	}

	result := (parts[0] << 24) | (parts[1] << 16) | (parts[2] << 8) | parts[3]
	return result, true
}
