//! Full-text search support, ported from the FTS methods of `Table`.

use super::{Error, Result, Table, Value};

impl Table<'_> {
    /// `Table.detect_fts`: the name of the FTS table indexing this table.
    pub fn detect_fts(&self) -> Result<Option<String>> {
        let sql = "SELECT name FROM sqlite_master\n    WHERE rootpage = 0\n    AND (\n        \
sql LIKE :like\n        OR sql LIKE :like2\n        OR (\n            tbl_name = :table\n            \
AND sql LIKE '%VIRTUAL TABLE%USING FTS%'\n        )\n    )";
        let params = vec![
            (
                "like".to_string(),
                Value::Text(format!(
                    "%VIRTUAL TABLE%USING FTS%content=[{}]%",
                    self.name
                )),
            ),
            (
                "like2".to_string(),
                Value::Text(format!(
                    "%VIRTUAL TABLE%USING FTS%content=\"{}\"%",
                    self.name
                )),
            ),
            ("table".to_string(), Value::Text(self.name.clone())),
        ];
        let rows = self.db.query_named(sql, &params)?;
        Ok(rows
            .rows
            .first()
            .and_then(|r| r[0].as_text().map(str::to_string)))
    }

    /// The `CREATE VIRTUAL TABLE` statement `enable_fts` would run.
    fn create_fts_sql(
        &self,
        columns: &[String],
        fts_version: &str,
        tokenize: Option<&str>,
    ) -> String {
        format!(
            "CREATE VIRTUAL TABLE [{table}_fts] USING {fts_version} (\n    {columns},{tokenize}\n    \
content=[{table}]\n)",
            table = self.name,
            columns = columns
                .iter()
                .map(|c| format!("[{}]", c))
                .collect::<Vec<_>>()
                .join(", "),
            fts_version = fts_version,
            tokenize = match tokenize {
                Some(t) => format!("\n    tokenize='{}',", t),
                None => String::new(),
            }
        )
    }

    /// `Table.enable_fts`.
    pub fn enable_fts(
        &self,
        columns: &[String],
        fts_version: &str,
        create_triggers: bool,
        tokenize: Option<&str>,
        replace: bool,
    ) -> Result<()> {
        let create_fts_sql = self.create_fts_sql(columns, fts_version, tokenize);
        let fts_name = format!("{}_fts", self.name);
        let mut should_recreate = false;
        if replace && self.db.table(&fts_name).exists()? {
            let fts_schema = self.db.table(&fts_name).schema()?;
            if fts_schema != create_fts_sql {
                should_recreate = true;
            }
            let existing: Vec<String> = self.triggers()?.into_iter().map(|(n, _)| n).collect();
            let has_triggers = ["_ai", "_ad", "_au"]
                .iter()
                .all(|s| existing.contains(&format!("{}{}", self.name, s)));
            if has_triggers != create_triggers {
                should_recreate = true;
            }
            if !should_recreate {
                return Ok(());
            }
        }
        if should_recreate {
            self.disable_fts()?;
        }
        self.db.execute(&create_fts_sql)?;
        self.populate_fts(columns)?;
        if create_triggers {
            let old_cols = columns
                .iter()
                .map(|c| format!("old.[{}]", c))
                .collect::<Vec<_>>()
                .join(", ");
            let new_cols = columns
                .iter()
                .map(|c| format!("new.[{}]", c))
                .collect::<Vec<_>>()
                .join(", ");
            let column_list = columns
                .iter()
                .map(|c| format!("[{}]", c))
                .collect::<Vec<_>>()
                .join(", ");
            let triggers = format!(
                "CREATE TRIGGER [{table}_ai] AFTER INSERT ON [{table}] BEGIN
  INSERT INTO [{table}_fts] (rowid, {columns}) VALUES (new.rowid, {new_cols});
END;
CREATE TRIGGER [{table}_ad] AFTER DELETE ON [{table}] BEGIN
  INSERT INTO [{table}_fts] ([{table}_fts], rowid, {columns}) VALUES('delete', old.rowid, {old_cols});
END;
CREATE TRIGGER [{table}_au] AFTER UPDATE ON [{table}] BEGIN
  INSERT INTO [{table}_fts] ([{table}_fts], rowid, {columns}) VALUES('delete', old.rowid, {old_cols});
  INSERT INTO [{table}_fts] (rowid, {columns}) VALUES (new.rowid, {new_cols});
END;",
                table = self.name,
                columns = column_list,
                old_cols = old_cols,
                new_cols = new_cols
            );
            self.db.execute(&triggers)?;
        }
        Ok(())
    }

    /// `Table.populate_fts`.
    pub fn populate_fts(&self, columns: &[String]) -> Result<()> {
        let column_list = columns
            .iter()
            .map(|c| format!("[{}]", c))
            .collect::<Vec<_>>()
            .join(", ");
        self.db.execute(&format!(
            "INSERT INTO [{table}_fts] (rowid, {columns})\n    SELECT rowid, {columns} FROM \
[{table}];",
            table = self.name,
            columns = column_list
        ))
    }

    /// `Table.disable_fts`.
    pub fn disable_fts(&self) -> Result<()> {
        let fts_table = self.detect_fts()?;
        if let Some(name) = &fts_table {
            self.db.table(name).drop(false)?;
        }
        // Drop the triggers that referenced the FTS table. The original
        // interpolates `None` into the LIKE pattern when there was no table.
        let pattern = format!(
            "% INSERT INTO [{}]%",
            fts_table.clone().unwrap_or_else(|| "None".to_string())
        );
        let rows = self.db.query(
            "SELECT name FROM sqlite_master\n    WHERE type = 'trigger'\n    AND sql LIKE ?",
            &[Value::Text(pattern)],
        )?;
        for row in &rows.rows {
            if let Some(name) = row[0].as_text() {
                self.db
                    .execute(&format!("DROP TRIGGER IF EXISTS [{}]", name))?;
            }
        }
        Ok(())
    }

    /// `Table.rebuild_fts`.
    pub fn rebuild_fts(&self) -> Result<()> {
        let fts_table = self.detect_fts()?.unwrap_or_else(|| self.name.clone());
        self.db.execute(&format!(
            "INSERT INTO [{table}]([{table}]) VALUES('rebuild');",
            table = fts_table
        ))
    }

    /// `Table.optimize`.
    pub fn optimize(&self) -> Result<()> {
        if let Some(fts_table) = self.detect_fts()? {
            self.db.execute(&format!(
                "INSERT INTO [{table}] ([{table}]) VALUES (\"optimize\");",
                table = fts_table
            ))?;
        }
        Ok(())
    }

    /// `Table.search_sql`.
    pub fn search_sql(
        &self,
        columns: &[String],
        order_by: Option<&str>,
        limit: Option<i64>,
        offset: Option<i64>,
    ) -> Result<String> {
        // Pick names for the CTE that cannot clash with the table name.
        let original = if self.name == "original" {
            "original_"
        } else {
            "original"
        };
        let (columns_sql, columns_with_prefix_sql) = if columns.is_empty() {
            ("*".to_string(), format!("[{}].*", original))
        } else {
            (
                columns
                    .iter()
                    .map(|c| format!("[{}]", c))
                    .collect::<Vec<_>>()
                    .join(",\n        "),
                columns
                    .iter()
                    .map(|c| format!("[{}].[{}]", original, c))
                    .collect::<Vec<_>>()
                    .join(",\n    "),
            )
        };
        let fts_table = self.detect_fts()?.ok_or_else(|| {
            Error::new(format!(
                "Full-text search is not configured for table '{}'",
                self.name
            ))
        })?;
        let virtual_table_using = self.db.table(&fts_table).virtual_table_using()?;
        let rank_implementation = if virtual_table_using.as_deref() == Some("FTS5") {
            format!("[{}].rank", fts_table)
        } else {
            format!("rank_bm25(matchinfo([{}], 'pcnalx'))", fts_table)
        };
        let mut limit_offset = String::new();
        if let Some(l) = limit {
            limit_offset.push_str(&format!(" limit {}", l));
        }
        if let Some(o) = offset {
            limit_offset.push_str(&format!(" offset {}", o));
        }
        Ok(format!(
            "with {original} as (
    select
        rowid,
        {columns}
    from [{dbtable}]
)
select
    {columns_with_prefix}
from
    [{original}]
    join [{fts_table}] on [{original}].rowid = [{fts_table}].rowid
where
    [{fts_table}] match :query
order by
    {order_by}
{limit_offset}",
            original = original,
            columns = columns_sql,
            dbtable = self.name,
            columns_with_prefix = columns_with_prefix_sql,
            fts_table = fts_table,
            order_by = order_by.map(str::to_string).unwrap_or(rank_implementation),
            limit_offset = limit_offset.trim()
        )
        .trim()
        .to_string())
    }
}

/// `Database.quote_fts`: wrap each token in double quotes.
pub fn quote_fts(query: &str) -> String {
    let mut query = query.to_string();
    if query.matches('"').count() % 2 == 1 {
        query.push('"');
    }
    // `re.split(r'\s+|(".*?")', query)`: split on whitespace runs, keeping
    // quoted sections as their own pieces.
    let chars: Vec<char> = query.chars().collect();
    let mut bits: Vec<String> = Vec::new();
    let mut current = String::new();
    let mut i = 0usize;
    while i < chars.len() {
        let c = chars[i];
        if c.is_whitespace() {
            if !current.is_empty() {
                bits.push(std::mem::take(&mut current));
            }
            while i < chars.len() && chars[i].is_whitespace() {
                i += 1;
            }
            continue;
        }
        if c == '"' {
            if !current.is_empty() {
                bits.push(std::mem::take(&mut current));
            }
            let start = i;
            i += 1;
            while i < chars.len() && chars[i] != '"' {
                i += 1;
            }
            if i < chars.len() {
                i += 1;
            }
            bits.push(chars[start..i].iter().collect());
            continue;
        }
        current.push(c);
        i += 1;
    }
    if !current.is_empty() {
        bits.push(current);
    }
    bits.into_iter()
        .filter(|b| !b.is_empty() && b != "\"\"")
        .map(|b| {
            if b.starts_with('"') {
                b
            } else {
                format!("\"{}\"", b)
            }
        })
        .collect::<Vec<_>>()
        .join(" ")
}

#[cfg(test)]
mod tests {
    use super::quote_fts;

    #[test]
    fn quotes_each_token() {
        assert_eq!(quote_fts("hello world"), "\"hello\" \"world\"");
        assert_eq!(quote_fts("hello NOT world"), "\"hello\" \"NOT\" \"world\"");
        assert_eq!(quote_fts("\"hello world\""), "\"hello world\"");
        assert_eq!(quote_fts("hello \"world"), "\"hello\" \"world\"");
    }
}
