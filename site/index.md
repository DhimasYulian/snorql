---
layout: home
hero:
  name: snorql
  text: Safe query strings for Go APIs
  tagline: Let clients filter, sort, page and populate your API, without letting them hurt your database. Snorql turns untrusted query strings and JSON bodies into a validated Go query, using only the fields, operators and relations you allow.
  actions:
    - theme: brand
      text: Get started
      link: /guide/getting-started
    - theme: alt
      text: Try the playground
      link: /playground
features:
  - icon: 🔎
    title: Rich filters
    details: 17 operators with $and, $or and $not, nested to ten levels, including through relations.
    link: /query/filters
    linkText: Filters
  - icon: ↕️
    title: Sort, fields, pagination
    details: Whitelisted sorting and field selection. Every request gets a bounded page, with a schema-enforced limit.
    link: /query/sort
    linkText: Sort
  - icon: 🔗
    title: Populate relations
    details: Eager-load related data with per-relation fields, filters, sorts and depth limits.
    link: /query/populate
    linkText: Populate
  - icon: Σ
    title: Group and aggregate
    details: groupBy and agg with count, sum and avg, validated so it can never produce invalid SQL.
    link: /query/aggregations
    linkText: Aggregations
  - icon: 📮
    title: HTTP QUERY and JSON
    details: Send large queries in a request body (RFC 10008). Same rules, identical result.
    link: /query/http-query
    linkText: JSON bodies
  - icon: 🛡️
    title: Secure by default
    details: Allow-list schema, typed values, resource limits, safe aliases. Fuzz-tested parsers.
    link: /reference/security
    linkText: Security
---

## How it works

You declare what is allowed once. Snorql enforces it on every request.

<div class="snorql-pipeline"><span>url.Values / JSON body</span><i>→</i><span>Parse</span><i>→</i><span>Build</span><i>→</i><span class="hot">Validate against Schema</span><i>→</i><span>*snorql.Query</span></div>

<div class="snorql-cards">
<div class="snorql-card"><div class="n">1</div><h4>Declare a schema</h4><p>Which fields can be filtered (and with which operators), sorted, selected, grouped, aggregated, or joined.</p></div>
<div class="snorql-card"><div class="n">2</div><h4>Parse and validate</h4><p>A query string or JSON body is parsed, built into a typed tree and checked against the schema. Anything else is a clear 4xx error.</p></div>
<div class="snorql-card"><div class="n">3</div><h4>Run it anywhere</h4><p>Use the typed <code>Query</code>, the built-in SQL builder, or the GORM and MongoDB adapters.</p></div>
</div>

```go
schema, _ := snorql.NewSchema("article").
    Filterable("title", snorql.TypeString, snorql.OpEq, snorql.OpContainsi).
    Filterable("views", snorql.TypeInt, snorql.OpGt, snorql.OpBetween).
    Sortable("title", "views").
    Selectable("id", "title", "views").
    MaxLimit(100).
    Build()

q, err := snorql.ParseRequest(r, schema) // GET ?query or QUERY + JSON body
```

[Read the introduction](/guide/introduction) · [Open the playground](/playground)
