//! The Rust side of yaml_bench.bx, with serde_yaml. serde_yaml doesn't merge
//! `<<` by itself: `apply_merge` on a Value does, then the types are filled
//! from it. It has no way to change a file and keep its comments.
use serde::{Deserialize, Serialize};
use std::time::Instant;

#[derive(Serialize, Deserialize)]
struct Item {
    item: String,
    cents: i64,
    hot: bool,
}

#[derive(Serialize, Deserialize)]
struct Cafe {
    id: i64,
    name: String,
    street: String,
    city: String,
    lat: f64,
    seats: i64,
    open: bool,
    taxes: Vec<f64>,
    note: String,
    menu: Vec<Item>,
}

#[derive(Serialize, Deserialize)]
struct Cafes {
    cafes: Vec<Cafe>,
}

fn parse() -> serde_yaml::Value {
    let text = std::fs::read_to_string("bench/cafes.yaml").unwrap();
    let mut v: serde_yaml::Value = serde_yaml::from_str(&text).unwrap();
    v.apply_merge().unwrap();
    v
}

fn decode() -> Cafes {
    let all: Cafes = serde_yaml::from_value(parse()).unwrap();
    assert_eq!(all.cafes.len(), 700);
    all
}

fn time(name: &str, f: impl Fn() -> usize) {
    let start = Instant::now();
    let mut n = 0;
    while start.elapsed().as_millis() < 1000 {
        std::hint::black_box(f());
        n += 1;
    }
    println!("{name} {:.2} ms", start.elapsed().as_secs_f64() * 1000.0 / n as f64);
}

fn main() {
    time("decode", || decode().cafes.len());
    time("parse", || parse().as_mapping().unwrap().len());
    time("decode encode", || serde_yaml::to_string(&decode()).unwrap().len());
}
