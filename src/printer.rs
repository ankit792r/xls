use crate::{
    defs::{Entry, ListMode},
    formatter::{formatted_entry_size, formatted_time},
    reader::EntryReturn,
    utils::get_user_name_by_id,
};

use terminal_size::{Width, terminal_size};

pub fn print_entries(entry_return: &EntryReturn, list_mode: &ListMode) {
    let (Width(width), _) = terminal_size().expect("Failed to get terminal size");
    match list_mode {
        ListMode::Default => dynamic_printer(&entry_return.entries, width as usize),
        ListMode::List => list_printer(&entry_return),
    }
}

pub fn dynamic_printer(entries: &[Entry], terminal_width: usize) {
    let entry_len = entries.len();

    for num_cols in (1..=entry_len).rev() {
        let num_rows = entry_len.div_ceil(num_cols);
        let mut grid = vec![vec![""; num_cols]; num_rows];

        for i in 0..num_rows {
            for j in 0..num_cols {
                let index = j * num_rows + i;

                if index.lt(&entry_len) {
                    grid[i][j] = &entries[index].name;
                }
            }
        }

        let mut col_widths = vec![0; num_cols];
        let mut total_width = 0;

        for j in 0..num_cols {
            let mut max_len = 0;

            for i in 0..num_rows {
                max_len = max_len.max(grid[i][j].len());
            }

            col_widths[j] = max_len + 2;
            total_width += col_widths[j];
        }

        if total_width.le(&terminal_width) || num_cols.eq(&1) {
            for row in grid {
                for (j, val) in row.iter().enumerate() {
                    print!("{:<width$}", val, width = col_widths[j]);
                }
                println!();
            }
            break;
        }
    }
}

fn list_printer(entry_return: &EntryReturn) {
    let rows = build_long_rows(&entry_return.entries);
    let widths = compute_column_widths(&rows);
    print_aligned_rows(&rows, &widths);
    println!("{}", "-".repeat(10));
    println!(
        "Dirs: {}  Files: {}  Links: {}",
        entry_return.counts.dirs, entry_return.counts.files, entry_return.counts.links
    )
}

fn build_long_rows(entries: &[Entry]) -> Vec<Vec<String>> {
    entries
        .iter()
        .map(|entry| {
            let mut row = Vec::new();

            if let Some(inode) = &entry.inode {
                row.push(inode.clone());
            }

            if let Some(perms) = &entry.permissions {
                row.push(perms.clone());
            }

            if let Some(owner) = entry.owner {
                row.push(get_user_name_by_id(owner));
            }

            if let Some(author) = entry.author {
                row.push(get_user_name_by_id(author));
            }

            if let Some(size) = entry.size {
                row.push(formatted_entry_size(size));
            }

            if let Some(modified) = entry.modified {
                let modified_str = formatted_time(modified, crate::defs::TimeStyle::ISO);
                row.push(modified_str);
            }

            row.push(entry.name.clone());
            row
        })
        .collect()
}

fn print_aligned_rows(rows: &[Vec<String>], widths: &[usize]) {
    for row in rows {
        for (i, col) in row.iter().enumerate() {
            let width = widths[i];

            if i == row.len() - 1 {
                // last column (name)
                print!("{}", col);
            } else {
                print!("{:<width$}  ", col, width = width);
            }
        }
        println!();
    }
}

fn compute_column_widths(rows: &[Vec<String>]) -> Vec<usize> {
    let mut widths = Vec::new();

    for row in rows {
        for (i, col) in row.iter().enumerate() {
            let len = col.len(); // later we’ll fix this for colors
            if i >= widths.len() {
                widths.push(len);
            } else {
                widths[i] = widths[i].max(len);
            }
        }
    }

    widths
}
