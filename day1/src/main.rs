/*
 * I have never written rust pls be gentle 
 * 
 * Problem:
 * identify the three most common IDs in the list. For example:
 * 
 * 57
 * 57
 * 55
 * 57
 * 76
 * 78
 * 57
 * 45
 * 43
 * 78
 * 43
 * 76
 * 43
 * 78
 * 57
 * 45
 * 57
 * 76
 * 43
 * 43
 * 76
 * 
 * In this list, the three most common IDs are 76, 57, and 43. Surely, these are the IDs for the gizmos, contraptions, and apparatuses! (Multiplying these IDs together gives 186276.)
 * 
 * Analyze your list of IDs. What do you get if you multiply together the three IDs which appear most often?
 **/
use std::{
    fs::File,
    io::{prelude::*, BufReader},
    path::Path,
    collections::HashMap,
    str::FromStr,
};

fn lines_from_file(filename: impl AsRef<Path>) -> Vec<String> {
    let file = File::open(filename).expect("no such file");
    let buf = BufReader::new(file);
    buf.lines()
        .map(|l| l.expect("failed to parse line"))
        .collect()
}

fn should_replace(current: &String, newCt: &i32, occ: &HashMap<&String, i32>, mode: &String, set: bool) -> bool {
    if set {
        return false;
    }

    if current.is_empty() {
        return true;
    }

    match mode.as_str() {
        "1" => return *newCt > occ[current],
        "2" => return *newCt < occ[current],
        _ => return *newCt > occ[current]
    }
}

fn main() {
    let args: Vec<String> = std::env::args().collect();
    let mode = args.get(1).expect("missing mode");
    println!("mode: {mode}");

    let file_path: &'static str = "data";
    println!("Reading test data file {file_path}");

    let contents = lines_from_file(file_path);

    let mut occ = HashMap::new();
    for line in contents.iter() {
        let ent = occ.entry(line).or_insert(0);
        *ent += 1;
    }


    // is this idiomatic?
    let mut top3: [String; 3] = [String::new(), String::new(), String::new()]; 
    for (num, count) in &occ {

        println!("{num}: {count}");

        let mut prev = String::new();
        let mut set = false;
        for i in 0..=top3.len()-1 { // does rust not have a (index, val) style of iteration over
                                    // arrays? obviously has a similar thing for hashmaps
            if should_replace(&top3[i], &count, &occ, mode, set) {
            // if !set && (top3[i].is_empty() || *count > occ[&top3[i]]) { // is the if the most idiomatic way to
                                                                        // do this?
                prev = top3[i].clone(); // performance cost
                set = true;

                let num_string = num.to_string();
                println!("new in place {i}: {num_string}");
                top3[i] = num_string;

            } 
            else if set {
                let prev_string = prev.to_string();
                top3[i] = prev_string;
            }
        }
    }


    let one = top3[0].clone(); // performance cost
    let one_val = occ.get(&one).expect("missing one val");
    let two = top3[1].clone(); // performance cost
    let two_val = occ.get(&two).expect("missing two val");
    let three = top3[2].clone(); // performance cost
    let three_val = occ.get(&three).expect("missing three val");
    println!("top 3:");
    println!("{one}: {one_val}");
    println!("{two}: {two_val}");
    println!("{three}: {three_val}");

    // are .unwrap() calls dangerous?
    let result = i32::from_str(&top3[0]).unwrap() * i32::from_str(&top3[1]).unwrap() * i32::from_str(&top3[2]).unwrap();
    println!("Result: {result}");
}
