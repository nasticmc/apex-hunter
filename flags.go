package main

// Original AC graphics flag enumeration. An absent packet is separate from
// a valid packet reporting AC_NO_FLAG.
func flagLabel(flag int) string {
	labels := [...]string{"NO FLAG", "BLUE", "YELLOW", "BLACK", "WHITE", "CHEQUERED", "PENALTY", "GREEN", "ORANGE"}
	if flag < 0 || flag >= len(labels) {
		return "UNKNOWN"
	}
	return labels[flag]
}
