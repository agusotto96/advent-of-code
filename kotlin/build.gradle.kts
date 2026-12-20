import org.gradle.api.tasks.testing.logging.TestExceptionFormat

plugins {
    kotlin("jvm") version "2.5.0"
    id("org.jetbrains.kotlinx.benchmark") version "0.6.0"
}

sourceSets.create("benchmark")

kotlin {
    jvmToolchain(25)
    target.compilations.getByName("benchmark")
        .associateWith(target.compilations.getByName("main"))
}

repositories {
    mavenCentral()
}

dependencies {
    testImplementation(kotlin("test"))
    "benchmarkImplementation"("org.jetbrains.kotlinx:kotlinx-benchmark-runtime:0.6.0")
}

benchmark {
    targets.register("benchmark")
    configurations.named("main") {
        warmups = 2
        iterations = 3
        iterationTime = 1
        iterationTimeUnit = "s"
        mode = "avgt"
        outputTimeUnit = "ns"
    }
}

tasks.test {
    useJUnitPlatform()

    testLogging {
        events("failed")
        exceptionFormat = TestExceptionFormat.FULL
        displayGranularity = 2
    }
}
