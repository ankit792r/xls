use users::get_user_by_uid;

pub fn get_user_name_by_id(id: u32) -> String {
    get_user_by_uid(id)
        .unwrap()
        .name()
        .to_string_lossy()
        .to_string()
}

pub fn truncate(s: &str, max: usize) -> String {
    if s.len() <= max {
        s.to_string()
    } else {
        format!("{}…", &s[..max - 1])
    }
}
