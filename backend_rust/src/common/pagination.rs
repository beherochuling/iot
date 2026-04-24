use serde::{Deserialize, Deserializer, Serialize};

#[derive(Debug, Deserialize)]
pub struct ListQuery {
    #[serde(default = "default_page")]
    #[serde(deserialize_with = "deserialize_i64")]
    pub page: i64,

    #[serde(default = "default_per_page")]
    #[serde(deserialize_with = "deserialize_i64")]
    pub per_page: i64,

    #[serde(default = "default_order_column")]
    pub order_column: String,

    #[serde(default = "default_order_direction")]
    pub order_direction: String,

    #[serde(default)]
    pub search: String,
}

impl ListQuery {
    pub fn normalized_page(&self) -> i64 {
        self.page.max(1)
    }

    pub fn normalized_per_page(&self) -> i64 {
        self.per_page.clamp(1, 100)
    }

    pub fn offset(&self) -> i64 {
        (self.normalized_page() - 1) * self.normalized_per_page()
    }
}

fn default_page() -> i64 {
    1
}

fn default_per_page() -> i64 {
    20
}

fn default_order_column() -> String {
    "id".to_string()
}

fn default_order_direction() -> String {
    "desc".to_string()
}

fn deserialize_i64<'de, D>(deserializer: D) -> Result<i64, D::Error>
where
    D: Deserializer<'de>,
{
    #[derive(Deserialize)]
    #[serde(untagged)]
    enum IntValue {
        Int(i64),
        String(String),
    }

    match IntValue::deserialize(deserializer)? {
        IntValue::Int(value) => Ok(value),
        IntValue::String(value) => value
            .trim()
            .parse::<i64>()
            .map_err(serde::de::Error::custom),
    }
}

#[derive(Debug, Serialize)]
pub struct PaginatedResponse<T> {
    pub total: i64,
    pub page: i64,
    pub per_page: i64,
    pub total_pages: i64,
    pub data: Vec<T>,
}

impl<T> PaginatedResponse<T> {
    pub fn new(data: Vec<T>, total: i64, page: i64, per_page: i64) -> Self {
        let page = page.max(1);
        let per_page = per_page.clamp(1, 100);
        let total_pages = if total == 0 {
            0
        } else {
            (total + per_page - 1) / per_page
        };
        Self {
            total,
            page,
            per_page,
            total_pages,
            data,
        }
    }
}

