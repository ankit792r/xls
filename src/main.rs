use std::path::Path;
mod defs;
mod formatter;
mod printer;
mod reader;
mod sorter;
mod utils;

use clap::Parser;

use crate::defs::Args;
use crate::printer::print_entries;
use crate::reader::list_directory;
use crate::sorter::sort_entires;

fn main() {
    let args = Args::parse();

    let sort_type = Args::parse_sort_type(&args);
    let ignore_mode = Args::parse_ignore_mode(&args);
    let list_mode = Args::parse_list_mode(&args);
    // let time_style = Args::parse_time_style(&args);

    let path = Path::new(&args.path);
    let mut entry_return = list_directory(path, &args, &ignore_mode);
    sort_entires(&mut entry_return.entries, &sort_type, args.reverse);

    print_entries(&entry_return, &list_mode);
}
