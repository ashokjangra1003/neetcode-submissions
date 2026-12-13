func maxArea(height []int) int {
    L, R := 0, len(height)-1
    best := 0

    for L < R {
        width := R - L 
        h := min(height[L], height[R])     // Go 1.21+ has built-in min
        water := width * h
        if water > best {
            best = water
        }

        if height[L] < height[R] {
            L++                        // move the shorter one
        } else {
            R--
        }
    }
    return best
}
