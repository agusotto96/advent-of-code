package y2021

fun depths(lines: Sequence<String>): LongArray =
    lines.map(String::toLong).toList().toLongArray()

fun depthIncrements(depths: LongArray, windowSize: Int = 1): Int {
    if (windowSize <= 0) return 0
    var increments = 0
    for (i in 0 until depths.size - windowSize) {
        if (depths[i] < depths[i + windowSize]) {
            increments++
        }
    }
    return increments
}
