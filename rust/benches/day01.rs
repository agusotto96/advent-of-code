use criterion::{criterion_group, criterion_main, BatchSize, Criterion};
use rust::y2021_d01::{depth_increments, depths};
use std::{hint::black_box, time::Duration};

fn day01(c: &mut Criterion) {
    let measurements = depths("../inputs/202101.txt").expect("could not read depths");
    let mut group = c.benchmark_group("day01");
    group.warm_up_time(Duration::from_secs(1));
    group.measurement_time(Duration::from_secs(3));
    group.sample_size(20);

    for (name, window_size) in [("part1", 1), ("part2", 3)] {
        group.bench_function(name, |b| {
            // Prepare each owned input outside the measured routine.
            b.iter_batched(
                || measurements.clone(),
                |input| depth_increments(black_box(input), black_box(window_size)),
                BatchSize::SmallInput,
            );
        });
    }
    group.finish();
}

criterion_group!(benches, day01);
criterion_main!(benches);
