## 用法

来源：

- [README](https://github.com/mkaski/pg_render/blob/v0.1.4/README.md)
- [Control](https://github.com/mkaski/pg_render/blob/v0.1.4/pg_render.control)
- [Cargo](https://github.com/mkaski/pg_render/blob/v0.1.4/Cargo.toml)
- [Release](https://github.com/mkaski/pg_render/releases/tag/v0.1.4)

`pg_render` 0.1.4 使用 SQL 值、JSON 和查询结果渲染 Liquid 模板。该版本支持 PostgreSQL 15–19，较早版本还支持 PostgreSQL 14。创建扩展需要超级用户，无需共享预加载或重启。

```sql
CREATE EXTENSION pg_render;
```

### `render(template text, input json|array|value)`

使用 [Liquid](https://shopify.github.io/liquid/) 语法，用查询结果渲染模板：

```sql
-- Single value
SELECT render('Total: {{ value }}', (SELECT count(*) FROM posts));

-- Multiple columns from one row
SELECT render(
    '<h1>{{ title }}</h1><p>{{ text }}</p>',
    (SELECT to_json(r) FROM (SELECT title, text FROM posts WHERE id = 1) r)
);

-- Loop over an array
SELECT render(
    '{% for v in values %} {{ v }} {% endfor %}',
    (SELECT array(SELECT title FROM posts))
);

-- Loop over multiple rows with multiple columns
SELECT render(
    '{% for row in rows %} {{ row.title }} - {{ row.author }} {% endfor %}',
    json_agg(to_json(posts.*))
) FROM posts;
```

### `render_agg(template text, input record|json|value)`

聚合渲染函数 -- 为每一行渲染模板：

```sql
-- Render each row from a derived table
SELECT render_agg('{{ title }} {{ text }}', props)
FROM (SELECT title, text FROM posts) AS props;

-- Render using json_build_object
SELECT render_agg(
    '<article><h1>{{ title }}</h1></article>',
    json_build_object('title', title)
) FROM posts;
```

### 使用存储的模板

```sql
SELECT render(
    (SELECT template FROM templates WHERE id = 'my_tpl'),
    (SELECT to_json(r) FROM (SELECT title, text FROM posts WHERE id = 1) r)
);
```

### PostgREST 集成

```sql
CREATE FUNCTION api.index() RETURNS "text/html" AS $$
SELECT render(
    '<html><body><h1>{{ title }}</h1></body></html>',
    (SELECT to_json(r) FROM (SELECT title FROM posts WHERE id = 1) r)
 ) $$ LANGUAGE sql;
```
