---
title: Interactive query builder
aside: false
---

# Interactive query builder

<p class="lead">Assemble a Snorql query by choosing fields, operators and relations, then copy it as a query string, a JSON body or <code>qs</code> code. Everything runs in your browser against the real engine, so what you copy is what Snorql accepts.</p>

<ClientOnly><QueryBuilder /></ClientOnly>

## How it works

The builder only offers what the [schema](/guide/schema) allows. Open **Schema** to switch between the examples or paste your own: a field without `Filterable` is not in the filter list, one without `Sortable` is not in the sort list, and so on.

Every change updates one query object. The tabs are different views of it:

| Tab | What it is |
| --- | --- |
| Query string | The `GET` request in [bracket notation](/query/parameters#syntax). |
| JSON body | The same query for an [HTTP `QUERY`](/query/http-query) request. |
| JavaScript | A [`qs`](https://github.com/ljharb/qs) snippet that produces the query string. |
| Parsed query | The validated `*snorql.Query`, as in the [reference pages](/query/parameters#reading-the-parsed-query). |
| SQL | What the [SQL builder](/integrations/sql) generates, for PostgreSQL, MySQL or SQLite. |

The status bar above the output shows `Valid`, or the exact error Snorql would return, for example when `limit` is above `MaxLimit`.

## Filters

A filter group joins its conditions with **AND**, **OR** or **NOT**, and groups nest. The builder writes the shape Snorql expects:

- Conditions on different fields become a plain implicit AND.
- Two operators on one field are rejected by Snorql, so the builder wraps them in `$and`. See [Several conditions on one field](/query/filters#several-conditions-on-one-field).
- `$not` takes exactly one filter, so several conditions under NOT are wrapped in `$and` first.
- Incomplete conditions (no value yet) are ignored until you fill them in.
- Date values are entered in UTC and sent as RFC 3339.

## Populate

Pick the relations to include. Each one has its own fields, sort, filters and nested relations, checked against **that relation's** schema.

Snorql [cannot mix](/query/populate#rules) the list form (`populate[0]=author`) with the keyed form (`populate[author][fields][0]=name`), and a keyed relation needs at least one option to be recorded. So the builder uses the list form while no relation has options, and the keyed form once any does. A relation left without options in the keyed form is omitted, and the builder tells you so.
