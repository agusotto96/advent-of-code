use std::{fs::File, io::BufRead, io::BufReader};

pub fn depths(path: &str) -> Result<Vec<i64>, Box<dyn std::error::Error>> {
    File::open(path)
        .map(BufReader::new)?
        .lines()
        .map(|line| Ok(line?.parse::<i64>()?))
        .collect()
}

pub fn depth_increments(depths: &[i64], window_size: usize) -> usize {
    if window_size == 0 {
        return 0;
    }
    let mut increments = 0;
    for i in 0..depths.len().saturating_sub(window_size) {
        if depths[i] < depths[i + window_size] {
            increments += 1;
        }
    }
    increments
}
