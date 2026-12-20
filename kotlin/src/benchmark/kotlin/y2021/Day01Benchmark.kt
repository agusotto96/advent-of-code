package y2021

import java.io.File
import kotlinx.benchmark.Benchmark
import kotlinx.benchmark.Scope
import kotlinx.benchmark.Setup
import kotlinx.benchmark.State

@State(Scope.Benchmark)
open class Day01Benchmark {

    private lateinit var measurements: List<Int>

    @Setup
    fun setup() {
        measurements = File("../inputs/202101.txt").useLines { depths(it).toList() }
    }

    @Benchmark
    fun part1(): Int = depthIncrements(measurements.asSequence(), 1)

    @Benchmark
    fun part2(): Int = depthIncrements(measurements.asSequence(), 3)

}
